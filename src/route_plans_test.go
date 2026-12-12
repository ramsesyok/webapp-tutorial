package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

func TestRoutePlanLifecycle(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "route-plans.sqlite")
	db, err := openDatabase(dbPath, testPassword)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	handler, err := newHandler(db, fstest.MapFS{}, []string{testViteOrigin}, false)
	if err != nil {
		t.Fatal(err)
	}
	send := func(cookie *http.Cookie, method, path, body string, tags ...string) *httptest.ResponseRecorder {
		request := httptest.NewRequest(method, "/api"+path, strings.NewReader(body))
		request.Header.Set("Origin", testViteOrigin)
		if body != "" {
			request.Header.Set("Content-Type", "application/json")
		}
		if cookie != nil {
			request.AddCookie(cookie)
		}
		for _, tag := range tags {
			request.Header.Add("If-Match", tag)
		}
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		return response
	}
	admin := loginForTest(t, handler, nil)
	createUser := func(loginID string) (User, *http.Cookie) {
		t.Helper()
		body := fmt.Sprintf(`{"loginId":%q,"password":%q}`, loginID, testPassword)
		var user User
		readAPIResponse(t, send(admin, "POST", "/users", body), http.StatusCreated, &user)
		response := send(nil, "POST", "/session", body)
		readAPIResponse(t, response, http.StatusOK, nil)
		return user, response.Result().Cookies()[0]
	}
	owner, ownerCookie := createUser("plan-owner")
	other, otherCookie := createUser("other-user")
	assign := func(id int, user User) {
		t.Helper()
		readAPIResponse(t, send(admin, "PUT", fmt.Sprintf("/places/%d/assignee", id),
			fmt.Sprintf(`{"assigneeId":%d}`, user.Id)), http.StatusOK, nil)
	}
	assign(1, owner)
	assign(2, owner)
	assign(3, other)

	const list = "/route-plans"
	requireAPIError(t, send(nil, "GET", list, ""), http.StatusUnauthorized, UNAUTHENTICATED)
	for _, body := range []string{
		`{"name":"巡回","placeIds":[1,1]}`,
		`{"name":"巡回","placeIds":[0]}`,
		`{"name":"巡回","placeIds":[999]}`,
		`{"name":"巡回","placeIds":[3]}`,
	} {
		requireAPIError(t, send(ownerCookie, "POST", list, body), http.StatusBadRequest, INVALIDINPUT)
	}

	const empty = `{"name":"巡回","placeIds":[]}`
	var plan RoutePlan
	created := send(ownerCookie, "POST", list, empty)
	readAPIResponse(t, created, http.StatusCreated, &plan)
	path := fmt.Sprintf("%s/%d", list, plan.Id)
	tag := created.Header().Get("ETag")
	if plan.CreatorId != owner.Id || plan.Status != Draft || plan.PlaceIds == nil || len(plan.PlaceIds) != 0 ||
		plan.History == nil || len(plan.History) != 0 || tag != fmt.Sprintf(`"route-plan-%d-v1"`, plan.Id) ||
		created.Header().Get("Location") != "/api"+path {
		t.Fatalf("unexpected draft: %+v %v", plan, created.Header())
	}
	for _, caller := range []struct {
		cookie *http.Cookie
		count  int
	}{{ownerCookie, 1}, {admin, 1}, {otherCookie, 0}} {
		var plans []RoutePlanSummary
		readAPIResponse(t, send(caller.cookie, "GET", list, ""), http.StatusOK, &plans)
		if plans == nil || len(plans) != caller.count {
			t.Fatalf("unexpected list: %+v", plans)
		}
	}
	requireAPIError(t, send(otherCookie, "GET", path, ""), http.StatusForbidden, FORBIDDEN)
	requireAPIError(t, send(admin, "GET", list+"/999", ""), http.StatusNotFound, ROUTEPLANNOTFOUND)
	requireAPIError(t, send(otherCookie, "PUT", path, empty, tag), http.StatusForbidden, FORBIDDEN)
	requireAPIError(t, send(otherCookie, "POST", path+"/submit", "", tag), http.StatusForbidden, FORBIDDEN)
	requireAPIError(t, send(ownerCookie, "POST", path+"/submit", "", tag), http.StatusBadRequest, INVALIDINPUT)
	requireAPIError(t, send(admin, "POST", path+"/approve", "", tag), http.StatusConflict, RoutePlanStateConflict)

	assign(3, owner)
	const original = `{"name":"巡回","placeIds":[1,2,3]}`
	const reordered = `{"name":"巡回","placeIds":[1,3,2]}`
	for _, invalidTags := range [][]string{nil, {"*"}, {tag, tag}, {tag + "," + tag}} {
		requireAPIError(t, send(ownerCookie, "PUT", path, original, invalidTags...), http.StatusBadRequest, INVALIDINPUT)
	}
	save := send(ownerCookie, "PUT", path, original, tag)
	readAPIResponse(t, save, http.StatusOK, nil)
	tag = save.Header().Get("ETag")

	if _, err := db.Exec(`
		CREATE TRIGGER reject_stop BEFORE INSERT ON route_plan_stops WHEN NEW.position = 2
		BEGIN SELECT RAISE(ABORT, 'stop insert failed'); END;
	`); err != nil {
		t.Fatal(err)
	}
	readAPIResponse(t, send(ownerCookie, "PUT", path, reordered, tag), http.StatusInternalServerError, nil)
	detail := send(ownerCookie, "GET", path, "")
	readAPIResponse(t, detail, http.StatusOK, &plan)
	if detail.Header().Get("ETag") != tag || !slices.Equal(plan.PlaceIds, []PlaceId{1, 2, 3}) {
		t.Fatalf("failed update changed the draft: %+v %v", plan, detail.Header())
	}
	if _, err := db.Exec("DROP TRIGGER reject_stop"); err != nil {
		t.Fatal(err)
	}

	save = send(ownerCookie, "PUT", path, reordered, tag)
	readAPIResponse(t, save, http.StatusOK, &plan)
	if !slices.Equal(plan.PlaceIds, []PlaceId{1, 3, 2}) {
		t.Fatalf("unexpected visit order: %v", plan.PlaceIds)
	}
	requireAPIError(t, send(ownerCookie, "PUT", path, original, tag), http.StatusPreconditionFailed, RoutePlanVersionMismatch)
	tag = save.Header().Get("ETag")
	requireAPIError(t, send(admin, "DELETE", "/places/3", ""), http.StatusConflict, PLACEINROUTEPLAN)

	assign(3, other)
	requireAPIError(t, send(ownerCookie, "POST", path+"/submit", "", tag), http.StatusBadRequest, INVALIDINPUT)
	assign(3, owner)
	submitted := send(ownerCookie, "POST", path+"/submit", "", tag)
	readAPIResponse(t, submitted, http.StatusOK, &plan)
	if plan.Status != Submitted || len(plan.History) != 1 || plan.History[0].ActorLoginId != owner.LoginId {
		t.Fatalf("unexpected submission: %+v", plan)
	}
	requireAPIError(t, send(ownerCookie, "PUT", path, original, tag), http.StatusPreconditionFailed, RoutePlanVersionMismatch)
	tag = submitted.Header().Get("ETag")
	requireAPIError(t, send(ownerCookie, "PUT", path, original, tag), http.StatusConflict, RoutePlanStateConflict)
	requireAPIError(t, send(ownerCookie, "POST", path+"/approve", "", tag), http.StatusForbidden, FORBIDDEN)

	if _, err := db.Exec(`
		CREATE TRIGGER reject_route_audit BEFORE INSERT ON audit_history WHEN NEW.route_plan_id IS NOT NULL
		BEGIN SELECT RAISE(ABORT, 'history insert failed'); END;
	`); err != nil {
		t.Fatal(err)
	}
	readAPIResponse(t, send(admin, "POST", path+"/return", "", tag), http.StatusInternalServerError, nil)
	detail = send(admin, "GET", path, "")
	readAPIResponse(t, detail, http.StatusOK, &plan)
	if detail.Header().Get("ETag") != tag || plan.Status != Submitted || len(plan.History) != 1 {
		t.Fatalf("failed audit insert changed the plan: %+v %v", plan, detail.Header())
	}
	if _, err := db.Exec("DROP TRIGGER reject_route_audit"); err != nil {
		t.Fatal(err)
	}

	returned := send(admin, "POST", path+"/return", "", tag)
	readAPIResponse(t, returned, http.StatusOK, &plan)
	if plan.Status != Draft || len(plan.History) != 2 || plan.History[0].PreviousStatus != Submitted ||
		plan.History[0].NewStatus != Draft || plan.History[0].ActorLoginId != initialLoginID {
		t.Fatalf("unexpected return: %+v", plan)
	}
	save = send(ownerCookie, "PUT", path, reordered, returned.Header().Get("ETag"))
	readAPIResponse(t, save, http.StatusOK, nil)
	submitted = send(ownerCookie, "POST", path+"/submit", "", save.Header().Get("ETag"))
	readAPIResponse(t, submitted, http.StatusOK, nil)
	tag = submitted.Header().Get("ETag")

	replies := make(chan *httptest.ResponseRecorder, 2)
	start := make(chan struct{})
	for range 2 {
		go func() {
			<-start
			replies <- send(admin, "POST", path+"/approve", "", tag)
		}()
	}
	close(start)
	statuses := map[int]int{}
	for range 2 {
		response := <-replies
		statuses[response.Code]++
		if response.Code == http.StatusPreconditionFailed {
			requireAPIError(t, response, http.StatusPreconditionFailed, RoutePlanVersionMismatch)
		}
	}
	if statuses[http.StatusOK] != 1 || statuses[http.StatusPreconditionFailed] != 1 {
		t.Fatalf("want one approval and one version conflict, got %v", statuses)
	}

	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := openDatabase(dbPath, "")
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	handler, err = newHandler(reopened, fstest.MapFS{}, []string{testViteOrigin}, false)
	if err != nil {
		t.Fatal(err)
	}
	detail = send(ownerCookie, "GET", path, "")
	readAPIResponse(t, detail, http.StatusOK, &plan)
	if plan.Status != Approved || !slices.Equal(plan.PlaceIds, []PlaceId{1, 3, 2}) ||
		len(plan.History) != 4 || plan.History[0].PreviousStatus != Submitted ||
		plan.History[0].NewStatus != Approved || plan.History[0].ActorLoginId != initialLoginID ||
		plan.History[0].ChangedAt.IsZero() {
		t.Fatalf("unexpected persisted plan: %+v", plan)
	}
	requireAPIError(t, send(admin, "POST", path+"/return", "", detail.Header().Get("ETag")), http.StatusConflict, RoutePlanStateConflict)
}
