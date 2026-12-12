package main

import (
	"context"
	"net/http"
	"slices"
	"sort"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

type routePresenceAPI struct {
	session sessionAPI
	origins []string
	rooms   *routePresenceRooms
}

type routePresenceFocus struct {
	Type    string   `json:"type"`
	PlaceID *PlaceId `json:"placeId"`
}

type routePresenceMember struct {
	ConnectionID string   `json:"connectionId"`
	LoginID      string   `json:"loginId"`
	PlaceID      *PlaceId `json:"placeId,omitempty"`
}

type routePresenceSnapshot struct {
	Type    string                `json:"type"`
	SelfID  string                `json:"selfId"`
	Members []routePresenceMember `json:"members"`
}

type routePresencePeer struct {
	member routePresenceMember
	update chan struct{}
}

type routePresenceRooms struct {
	mu    sync.Mutex
	plans map[RoutePlanId]map[string]*routePresencePeer
}

func newRoutePresenceRooms() *routePresenceRooms {
	return &routePresenceRooms{plans: make(map[RoutePlanId]map[string]*routePresencePeer)}
}

func (rooms *routePresenceRooms) join(planID RoutePlanId, loginID string) (string, <-chan struct{}) {
	peer := &routePresencePeer{
		member: routePresenceMember{ConnectionID: randomToken(12), LoginID: loginID},
		update: make(chan struct{}, 1),
	}
	rooms.mu.Lock()
	defer rooms.mu.Unlock()
	if rooms.plans[planID] == nil {
		rooms.plans[planID] = make(map[string]*routePresencePeer)
	}
	members := rooms.plans[planID]
	members[peer.member.ConnectionID] = peer
	signalPresence(members)
	return peer.member.ConnectionID, peer.update
}

func (rooms *routePresenceRooms) leave(planID RoutePlanId, connectionID string) {
	rooms.mu.Lock()
	defer rooms.mu.Unlock()
	members := rooms.plans[planID]
	delete(members, connectionID)
	if len(members) == 0 {
		delete(rooms.plans, planID)
	}
	signalPresence(members)
}

func (rooms *routePresenceRooms) focus(planID RoutePlanId, connectionID string, placeID *PlaceId) {
	rooms.mu.Lock()
	defer rooms.mu.Unlock()
	members := rooms.plans[planID]
	if peer := members[connectionID]; peer != nil {
		peer.member.PlaceID = placeID
		signalPresence(members)
	}
}

func (rooms *routePresenceRooms) snapshot(planID RoutePlanId) []routePresenceMember {
	rooms.mu.Lock()
	defer rooms.mu.Unlock()
	members := make([]routePresenceMember, 0, len(rooms.plans[planID]))
	for _, peer := range rooms.plans[planID] {
		members = append(members, peer.member)
	}
	sort.Slice(members, func(i, j int) bool { return members[i].ConnectionID < members[j].ConnectionID })
	return members
}

func signalPresence(members map[string]*routePresencePeer) {
	// スナップショットは常に最新状態から作る。未処理の通知があれば同じ通知を追加しない。
	for _, peer := range members {
		select {
		case peer.update <- struct{}{}:
		default:
		}
	}
}

const presenceHeartbeat = 5 * time.Second
const presenceTimeout = 20 * time.Second

func (api routePresenceAPI) ConnectRoutePlanPresence(w http.ResponseWriter, r *http.Request, id RoutePlanId) {
	origins := r.Header.Values("Origin")
	if len(origins) != 1 || !slices.Contains(api.origins, origins[0]) {
		writeJSON(w, http.StatusForbidden, Error{Code: INVALIDORIGIN, Message: "このオリジンからは接続できません。"})
		return
	}
	if !websocket.IsWebSocketUpgrade(r) {
		badRequest(w, "WebSocketで接続してください。")
		return
	}
	session := requestSession(r)
	plan, err := readRoutePlan(r.Context(), api.session.db, id)
	if err != nil {
		routePlanReadError(w, err)
		return
	}
	if !canViewRoutePlan(session.user, plan) {
		forbidden(w)
		return
	}
	upgrader := websocket.Upgrader{
		HandshakeTimeout: 5 * time.Second,
		CheckOrigin:      func(request *http.Request) bool { return request.Header.Get("Origin") == origins[0] },
	}
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}

	connectionID, updates := api.rooms.join(id, session.user.LoginId)
	ctx, cancel := context.WithCancel(r.Context())
	done := make(chan struct{})
	conn.SetReadLimit(1024)
	_ = conn.SetReadDeadline(time.Now().Add(presenceTimeout))
	conn.SetPongHandler(func(string) error { return conn.SetReadDeadline(time.Now().Add(presenceTimeout)) })
	go func() {
		defer close(done)
		api.readFocus(ctx, conn, session, id, connectionID)
	}()
	defer func() {
		cancel()
		conn.Close()
		<-done
		api.rooms.leave(id, connectionID)
	}()
	heartbeat := time.NewTicker(presenceHeartbeat)
	defer heartbeat.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-done:
			return
		case <-updates:
		case <-heartbeat.C:
			if err := conn.WriteControl(websocket.PingMessage, nil, time.Now().Add(3*time.Second)); err != nil {
				return
			}
		}
		if !api.sendPresence(ctx, conn, session, id, connectionID) {
			return
		}
	}
}

func (api routePresenceAPI) readFocus(ctx context.Context, conn *websocket.Conn, session *authenticatedSession, id RoutePlanId, connectionID string) {
	for {
		var focus routePresenceFocus
		if err := conn.ReadJSON(&focus); err != nil || focus.Type != "focus" {
			return
		}
		user, err := api.session.readSessionUser(ctx, session.tokenHash)
		if err != nil {
			return
		}
		plan, err := readRoutePlan(ctx, api.session.db, id)
		if err != nil || !canViewRoutePlan(user, plan) {
			return
		}
		if focus.PlaceID != nil {
			// 作成者と管理者だけが下書きの編集中情報を公開できる。
			if plan.summary.Status != Draft {
				continue
			}
			creator, err := routePlanCreator(ctx, api.session.db, plan)
			if err != nil {
				return
			}
			if _, err := readPlaceForUser(ctx, api.session.db, creator, *focus.PlaceID); err != nil {
				continue
			}
		}
		api.rooms.focus(id, connectionID, focus.PlaceID)
	}
}

func (api routePresenceAPI) sendPresence(ctx context.Context, conn *websocket.Conn, session *authenticatedSession, id RoutePlanId, connectionID string) bool {
	user, err := api.session.readSessionUser(ctx, session.tokenHash)
	if err != nil {
		return false
	}
	plan, err := readRoutePlan(ctx, api.session.db, id)
	if err != nil || !canViewRoutePlan(user, plan) {
		return false
	}
	members := api.rooms.snapshot(id)
	for i := range members {
		if members[i].PlaceID == nil {
			continue
		}
		if plan.summary.Status != Draft {
			members[i].PlaceID = nil
			continue
		}
		// 担当を外れた拠点は、以前の選択が残っていても配信しない。
		if _, err := readPlaceForUser(ctx, api.session.db, user, *members[i].PlaceID); err != nil {
			members[i].PlaceID = nil
		}
	}
	_ = conn.SetWriteDeadline(time.Now().Add(3 * time.Second))
	return conn.WriteJSON(routePresenceSnapshot{Type: "presence", SelfID: connectionID, Members: members}) == nil
}
