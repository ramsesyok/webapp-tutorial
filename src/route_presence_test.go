package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/gorilla/websocket"
)

func TestLevel9RoutePresence(t *testing.T) {
	db, err := openDatabase(":memory:", testPassword)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	handler, err := newHandler(db, fstest.MapFS{}, []string{testViteOrigin}, false)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(handler)
	defer server.Close()
	admin := loginForTest(t, handler, nil)

	send := func(cookie *http.Cookie, method, path, body, etag string) *httptest.ResponseRecorder {
		request := httptest.NewRequest(method, "/api"+path, strings.NewReader(body))
		request.Header.Set("Origin", testViteOrigin)
		if body != "" {
			request.Header.Set("Content-Type", "application/json")
		}
		if etag != "" {
			request.Header.Set("If-Match", etag)
		}
		if cookie != nil {
			request.AddCookie(cookie)
		}
		reply := httptest.NewRecorder()
		handler.ServeHTTP(reply, request)
		return reply
	}
	addUser := func(name string) (User, *http.Cookie) {
		t.Helper()
		body := fmt.Sprintf(`{"loginId":%q,"password":%q}`, name, testPassword)
		var user User
		readAPIResponse(t, send(admin, "POST", "/users", body, ""), http.StatusCreated, &user)
		response := send(nil, "POST", "/session", body, "")
		readAPIResponse(t, response, http.StatusOK, nil)
		return user, response.Result().Cookies()[0]
	}
	creator, owner := addUser("presence-owner")
	_, unrelated := addUser("presence-outsider")
	for _, id := range []int{1, 2} {
		readAPIResponse(t, send(admin, "PUT", fmt.Sprintf("/places/%d/assignee", id),
			fmt.Sprintf(`{"assigneeId":%d}`, creator.Id), ""), http.StatusOK, nil)
	}
	var plan RoutePlan
	create := send(owner, "POST", "/route-plans", `{"name":"共同巡回","placeIds":[1,2]}`, "")
	readAPIResponse(t, create, http.StatusCreated, &plan)
	path := fmt.Sprintf("/route-plans/%d", plan.Id)
	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/api" + path + "/presence"

	connect := func(cookie *http.Cookie, origin string, status int) *websocket.Conn {
		t.Helper()
		headers := http.Header{"Origin": []string{origin}}
		if cookie != nil {
			headers.Set("Cookie", cookie.Name+"="+cookie.Value)
		}
		dialer := websocket.Dialer{HandshakeTimeout: 3 * time.Second}
		conn, response, err := dialer.Dial(wsURL, headers)
		if status == http.StatusSwitchingProtocols {
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { conn.Close() })
			return conn
		}
		if response == nil || response.StatusCode != status || err == nil {
			t.Fatalf("want handshake status %d, got %v (%v)", status, response, err)
		}
		response.Body.Close()
		return nil
	}
	expect := func(conn *websocket.Conn, check func(routePresenceSnapshot) bool) {
		t.Helper()
		conn.SetReadDeadline(time.Now().Add(3 * time.Second))
		for {
			var snapshot routePresenceSnapshot
			if err := conn.ReadJSON(&snapshot); err != nil {
				t.Fatal(err)
			}
			if snapshot.Type != "presence" || snapshot.SelfID == "" {
				t.Fatalf("unexpected message %+v", snapshot)
			}
			if check(snapshot) {
				return
			}
		}
	}
	hasFocus := func(name string, id PlaceId) func(routePresenceSnapshot) bool {
		return func(snapshot routePresenceSnapshot) bool {
			for _, member := range snapshot.Members {
				if member.LoginID == name && member.PlaceID != nil && *member.PlaceID == id {
					return true
				}
			}
			return false
		}
	}
	focus := func(conn *websocket.Conn, id PlaceId) {
		t.Helper()
		if err := conn.WriteJSON(routePresenceFocus{Type: "focus", PlaceID: &id}); err != nil {
			t.Fatal(err)
		}
	}

	connect(nil, testViteOrigin, http.StatusUnauthorized)
	connect(owner, "http://127.0.0.1:7888", http.StatusForbidden)
	connect(unrelated, testViteOrigin, http.StatusForbidden)
	observer := connect(admin, testViteOrigin, http.StatusSwitchingProtocols)
	editor := connect(owner, testViteOrigin, http.StatusSwitchingProtocols)
	focus(editor, 1)
	expect(observer, hasFocus(creator.LoginId, 1))
	focus(observer, 2)
	expect(editor, hasFocus(initialLoginID, 2))

	editor.Close()
	expect(observer, func(snapshot routePresenceSnapshot) bool { return len(snapshot.Members) == 1 })
	editor = connect(owner, testViteOrigin, http.StatusSwitchingProtocols)
	focus(editor, 1)
	expect(observer, hasFocus(creator.LoginId, 1))

	etag := create.Header().Get("ETag")
	requireAPIError(t, send(admin, "PUT", path, `{"name":"共同巡回","placeIds":[1,3]}`, etag),
		http.StatusBadRequest, INVALIDINPUT)
	readAPIResponse(t, send(admin, "PUT", path, `{"name":"共同巡回","placeIds":[2,1]}`, etag), http.StatusOK, nil)
	requireAPIError(t, send(owner, "PUT", path, `{"name":"共同巡回","placeIds":[1,2]}`, etag),
		http.StatusPreconditionFailed, RoutePlanVersionMismatch)
	readAPIResponse(t, send(admin, "PUT", fmt.Sprintf("/users/%d/disabled", creator.Id), "", ""), http.StatusNoContent, nil)
	focus(editor, 2)
	expect(observer, func(snapshot routePresenceSnapshot) bool { return len(snapshot.Members) == 1 })
}
