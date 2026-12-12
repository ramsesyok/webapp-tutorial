package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"
)

func TestLevel7PlaceSearch(t *testing.T) {
	db, err := openDatabaseWithSamples(":memory:", testPassword, true)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	handler, err := newHandler(db, fstest.MapFS{}, []string{testViteOrigin}, false)
	if err != nil {
		t.Fatal(err)
	}
	admin := loginForTest(t, handler, nil)
	get := func(cookie *http.Cookie, path string) *httptest.ResponseRecorder {
		return apiRequest(handler, "GET", "/api"+path, "", testViteOrigin, cookie)
	}
	var first, second, beyond PlacePage
	readAPIResponse(t, get(admin, "/places"), http.StatusOK, &first)
	readAPIResponse(t, get(admin, "/places?page=2"), http.StatusOK, &second)
	readAPIResponse(t, get(admin, "/places?page=999"), http.StatusOK, &beyond)
	if first.Total != 2403 || first.Page != 1 || first.PageSize != 20 || len(first.Items) != 20 ||
		second.Total != first.Total || second.Page != 2 || len(second.Items) != 20 ||
		first.Items[19].Id >= second.Items[0].Id || beyond.Items == nil || len(beyond.Items) != 0 {
		t.Fatal("unexpected page totals or order")
	}
	for _, path := range []string{"/places?page=0", "/places?pageSize=101", "/places/pins",
		"/places/pins?bbox=NaN,0,0,0", "/places/pins?bbox=-181,0,1,1", "/places/pins?bbox=0,1,1,0"} {
		requireAPIError(t, get(admin, path), http.StatusBadRequest, INVALIDINPUT)
	}
	bounds := "/places/pins?bbox=170,-30,-170,0&category=nature"
	var pins []PlaceSummary
	readAPIResponse(t, get(admin, bounds), http.StatusOK, &pins)
	var east, west bool
	for _, pin := range pins {
		east = east || pin.Longitude >= 170
		west = west || pin.Longitude <= -170
		if pin.Category != Nature || pin.Longitude > -170 && pin.Longitude < 170 {
			t.Fatalf("unexpected pin %+v", pin)
		}
	}
	if !east || !west {
		t.Fatal("date line search must include both sides")
	}
	const login = `{"loginId":"level7-assignee","password":"` + testPassword + `"}`
	var user User
	readAPIResponse(t, apiRequest(handler, "POST", "/api/users", login, testViteOrigin, admin), http.StatusCreated, &user)
	session := apiRequest(handler, "POST", "/api/session", login, testViteOrigin, nil)
	readAPIResponse(t, session, http.StatusOK, nil)
	assignee := session.Result().Cookies()[0]
	id := pins[0].Id
	readAPIResponse(t, apiRequest(handler, "PUT", fmt.Sprintf("/api/places/%d/assignee", id),
		fmt.Sprintf(`{"assigneeId":%d}`, user.Id), testViteOrigin, admin), http.StatusOK, nil)
	readAPIResponse(t, get(assignee, bounds), http.StatusOK, &pins)
	readAPIResponse(t, get(assignee, "/places?category=nature"), http.StatusOK, &first)
	if len(pins) != 1 || pins[0].Id != id || first.Total != 1 || len(first.Items) != 1 || first.Items[0].Id != id {
		t.Fatal("pin search and paging must limit results to the same visible places")
	}
}
