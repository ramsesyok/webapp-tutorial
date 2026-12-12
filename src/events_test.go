package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

func TestLevel6Notifications(t *testing.T) {
	db, err := openDatabase(":memory:", testPassword)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	handler, err := newHandler(db, fstest.MapFS{}, []string{testViteOrigin}, false)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	client := &http.Client{Timeout: 10 * time.Second}
	admin := loginForTest(t, handler, nil)
	send := func(cookie *http.Cookie, method, path, body string, etag string) *httptest.ResponseRecorder {
		request := httptest.NewRequest(method, "/api"+path, strings.NewReader(body))
		request.Header.Set("Origin", testViteOrigin)
		if body != "" {
			request.Header.Set("Content-Type", "application/json")
		}
		if cookie != nil {
			request.AddCookie(cookie)
		}
		if etag != "" {
			request.Header.Set("If-Match", etag)
		}
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		return response
	}
	createUser := func(loginID string) (User, *http.Cookie) {
		t.Helper()
		body := fmt.Sprintf(`{"loginId":%q,"password":%q}`, loginID, testPassword)
		var user User
		readAPIResponse(t, send(admin, "POST", "/users", body, ""), http.StatusCreated, &user)
		login := send(nil, "POST", "/session", body, "")
		readAPIResponse(t, login, http.StatusOK, nil)
		return user, login.Result().Cookies()[0]
	}
	assign := func(placeID int, user User) {
		t.Helper()
		readAPIResponse(t, send(admin, "PUT", fmt.Sprintf("/places/%d/assignee", placeID),
			fmt.Sprintf(`{"assigneeId":%d}`, user.Id), ""), http.StatusOK, nil)
	}
	connect := func(cookie *http.Cookie) *bufio.Reader {
		t.Helper()
		request, err := http.NewRequest("GET", server.URL+"/api/events", nil)
		if err != nil {
			t.Fatal(err)
		}
		request.AddCookie(cookie)
		response, err := client.Do(request)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { response.Body.Close() })
		if response.StatusCode != http.StatusOK || response.Header.Get("Content-Type") != "text/event-stream" ||
			response.Header.Get("Cache-Control") != "no-store" {
			t.Fatalf("unexpected SSE response %s %v", response.Status, response.Header)
		}
		return bufio.NewReader(response.Body)
	}
	expect := func(stream *bufio.Reader, kind string, id int32) {
		t.Helper()
		for {
			line, err := stream.ReadString('\n')
			if err != nil {
				t.Fatal(err)
			}
			if line == "event: notification\n" {
				data, err := stream.ReadString('\n')
				var got notification
				if err != nil || json.Unmarshal([]byte(strings.TrimPrefix(data, "data: ")), &got) != nil ||
					got != (notification{Type: kind, ResourceID: id}) {
					t.Fatalf("want %s (ID %d), got %q (%v)", kind, id, data, err)
				}
				if id == 0 && strings.Contains(data, "resourceId") {
					t.Fatalf("refresh leaked a resource ID: %s", data)
				}
				if blank, err := stream.ReadString('\n'); err != nil || blank != "\n" {
					t.Fatalf("incomplete frame: %q (%v)", blank, err)
				}
				return
			}
		}
	}

	requireAPIError(t, send(nil, "GET", "/events", "", ""), http.StatusUnauthorized, UNAUTHENTICATED)
	owner, ownerCookie := createUser("owner")
	other, otherCookie := createUser("other")
	adminStream := connect(admin)
	ownerStream := connect(ownerCookie)
	otherStream := connect(otherCookie)

	assign(1, owner)
	expect(adminStream, placeAssignmentChanged, 1)
	expect(ownerStream, placeAssignmentChanged, 1)
	assign(1, owner) // A no-op must not enqueue another notification.
	assign(2, owner)
	expect(adminStream, placeAssignmentChanged, 2)
	expect(ownerStream, placeAssignmentChanged, 2)

	var plan RoutePlan
	created := send(ownerCookie, "POST", "/route-plans", `{"name":"巡回","placeIds":[1,2]}`, "")
	readAPIResponse(t, created, http.StatusCreated, &plan)
	path := fmt.Sprintf("/route-plans/%d", plan.Id)
	transition := func(cookie *http.Cookie, action, tag string) string {
		t.Helper()
		response := send(cookie, "POST", path+"/"+action, "", tag)
		readAPIResponse(t, response, http.StatusOK, nil)
		return response.Header().Get("ETag")
	}
	tag := transition(ownerCookie, "submit", created.Header().Get("ETag"))
	requireAPIError(t, send(admin, "POST", path+"/approve", "", created.Header().Get("ETag")),
		http.StatusPreconditionFailed, RoutePlanVersionMismatch)
	if _, err := db.Exec(`
		CREATE TRIGGER reject_route_result BEFORE INSERT ON audit_history
		BEGIN SELECT RAISE(ABORT, 'history insert failed'); END;
	`); err != nil {
		t.Fatal(err)
	}
	readAPIResponse(t, send(admin, "POST", path+"/approve", "", tag), http.StatusInternalServerError, nil)
	if _, err := db.Exec("DROP TRIGGER reject_route_result"); err != nil {
		t.Fatal(err)
	}
	tag = transition(admin, "return", tag)
	expect(adminStream, routePlanReturned, plan.Id)
	expect(ownerStream, routePlanReturned, plan.Id)
	tag = transition(ownerCookie, "submit", tag)
	transition(admin, "approve", tag)
	expect(adminStream, routePlanApproved, plan.Id)
	expect(ownerStream, routePlanApproved, plan.Id)
	readAPIResponse(t, send(ownerCookie, "GET", path, "", ""), http.StatusOK, &plan)
	if plan.Status != Approved || len(plan.History) != 4 {
		t.Fatalf("approval was not committed: %+v", plan)
	}

	assign(1, other)
	expect(adminStream, placeAssignmentChanged, 1)
	expect(ownerStream, placesRefresh, 0)
	// The other stream gets this assignment first, proving that the earlier place and plan IDs did not reach it.
	expect(otherStream, placeAssignmentChanged, 1)
	requireAPIError(t, send(ownerCookie, "GET", "/places/1", "", ""), http.StatusForbidden, FORBIDDEN)

	readAPIResponse(t, send(ownerCookie, "DELETE", "/session", "", ""), http.StatusNoContent, nil)
	assign(1, owner)
	if line, err := ownerStream.ReadString('\n'); line != "" || !errors.Is(err, io.EOF) {
		t.Fatalf("want revoked stream to close, got %q (%v)", line, err)
	}
	requireAPIError(t, send(ownerCookie, "GET", "/events", "", ""), http.StatusUnauthorized, UNAUTHENTICATED)
}
