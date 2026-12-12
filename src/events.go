package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"
)

const (
	placeAssignmentChanged = "place-assignment-changed"
	placesRefresh          = "places-refresh"
	routePlanApproved      = "route-plan-approved"
	routePlanReturned      = "route-plan-returned"
	placeImportUpdated     = "place-import-updated"
	eventHeartbeat         = 15 * time.Second
)

// changeEvent stays inside Go. The stream sends only the notification below.
type changeEvent struct {
	kind               string
	resourceID         int32
	previousAssigneeID *UserId
	assigneeID         *UserId
	creatorID          UserId
}

type notification struct {
	Type       string `json:"type"`
	ResourceID int32  `json:"resourceId,omitempty"`
}

type eventHub struct {
	mu          sync.Mutex
	subscribers map[chan changeEvent]struct{}
}

func newEventHub() *eventHub {
	return &eventHub{subscribers: make(map[chan changeEvent]struct{})}
}

func (hub *eventHub) subscribe() (chan changeEvent, func()) {
	updates := make(chan changeEvent, 16)
	hub.mu.Lock()
	hub.subscribers[updates] = struct{}{}
	hub.mu.Unlock()

	return updates, func() {
		hub.mu.Lock()
		delete(hub.subscribers, updates)
		hub.mu.Unlock()
	}
}

func (hub *eventHub) publish(event changeEvent) {
	hub.mu.Lock()
	defer hub.mu.Unlock()
	for updates := range hub.subscribers {
		select {
		case updates <- event:
		default:
			// 遅い購読者で保存処理を止めない。切断後はSPAが最新状態を取得する。
			delete(hub.subscribers, updates)
			close(updates)
		}
	}
}

type eventAPI struct {
	session sessionAPI
	events  *eventHub
}

func (api eventAPI) StreamEvents(w http.ResponseWriter, r *http.Request) {
	if _, ok := w.(http.Flusher); !ok {
		http.Error(w, "Streaming is unavailable", http.StatusInternalServerError)
		return
	}
	// 購読を登録してから接続確立を伝え、クライアントの初回取得との間に変更を取りこぼさない。
	updates, unsubscribe := api.events.subscribe()
	defer unsubscribe()

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	if !flushEvent(w, "retry: 2000\n: connected\n\n") {
		return
	}

	ctx := r.Context()
	session := requestSession(r)
	heartbeat := time.NewTicker(eventHeartbeat)
	defer heartbeat.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-heartbeat.C:
			if _, err := api.session.readSessionUser(ctx, session.tokenHash); err != nil ||
				!flushEvent(w, ": keep-alive\n\n") {
				return
			}
		case event, ok := <-updates:
			if !ok {
				return
			}
			// Cookieの有効性と閲覧権限は、長時間接続でも配信時に確認する。
			user, err := api.session.readSessionUser(ctx, session.tokenHash)
			if err != nil {
				return
			}
			session.user = user
			message, err := api.visibleNotification(r, event)
			if err != nil {
				return
			}
			if message.Type != "" {
				data, _ := json.Marshal(message)
				if !flushEvent(w, fmt.Sprintf("event: notification\ndata: %s\n\n", data)) {
					return
				}
			}
		}
	}
}

func (api eventAPI) visibleNotification(r *http.Request, event changeEvent) (notification, error) {
	user := requestSession(r).user
	message := notification{Type: event.kind, ResourceID: event.resourceID}
	if event.kind == placeImportUpdated {
		if user.Role == Admin && user.Id == event.creatorID {
			return message, nil
		}
		return notification{}, nil
	}
	if event.kind != placeAssignmentChanged {
		if user.Role == Admin || user.Id == event.creatorID {
			return message, nil
		}
		return notification{}, nil
	}

	wasAssignee := event.previousAssigneeID != nil && *event.previousAssigneeID == user.Id
	becameAssignee := event.assigneeID != nil && *event.assigneeID == user.Id
	if user.Role != Admin && !wasAssignee && !becameAssignee {
		return notification{}, nil
	}
	// 配信を待つ間に担当が再度変わることがあるため、詳細GETと同じルールを使う。
	_, err := readAccessiblePlace(r, api.session.db, event.resourceID)
	if err == nil {
		return message, nil
	}
	if errors.Is(err, errForbidden) || errors.Is(err, sql.ErrNoRows) {
		if wasAssignee {
			return notification{Type: placesRefresh}, nil
		}
		return notification{}, nil
	}
	return notification{}, err
}

func flushEvent(w http.ResponseWriter, frame string) bool {
	controller := http.NewResponseController(w)
	// 接続を維持したまま読み取りが止まった場合に、書き込みを打ち切る。
	_ = controller.SetWriteDeadline(time.Now().Add(5 * time.Second))
	if _, err := fmt.Fprint(w, frame); err != nil || controller.Flush() != nil {
		return false
	}
	_ = controller.SetWriteDeadline(time.Time{})
	return true
}
