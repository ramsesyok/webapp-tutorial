package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

func TestLevel8PlaceImports(t *testing.T) {
	db, err := openDatabase(":memory:", testPassword)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	handler, err := newHandler(db, fstest.MapFS{}, []string{testViteOrigin}, false)
	if err != nil {
		t.Fatal(err)
	}
	admin := loginForTest(t, handler, nil)
	post := func(path, key, input string) *httptest.ResponseRecorder {
		t.Helper()
		body, err := json.Marshal(PlaceImportInput{Csv: input})
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest("POST", "/api"+path, strings.NewReader(string(body)))
		req.AddCookie(admin)
		req.Header.Set("Origin", testViteOrigin)
		req.Header.Set("Content-Type", "application/json")
		if key != "" {
			req.Header.Set("Idempotency-Key", key)
		}
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, req)
		return response
	}
	get := func(path string) *httptest.ResponseRecorder {
		return apiRequest(handler, "GET", "/api"+path, "", testViteOrigin, admin)
	}
	count := func(want int) {
		t.Helper()
		var page PlacePage
		readAPIResponse(t, get("/places"), http.StatusOK, &page)
		if page.Total != want {
			t.Fatalf("total %d, want %d", page.Total, want)
		}
	}

	header := strings.Join(placeCSVHeader, ",") + "\n"
	good := header + "\"=演習,拠点\",nature,139,35,\"複数\n行\"\n"
	bad := good + "範囲外,food,139,100,\n"
	var preview PlaceImportPreview
	readAPIResponse(t, post("/place-imports/validate", "", bad), http.StatusOK, &preview)
	if len(preview.Rows) != 1 || preview.Rows[0].Line != 2 || len(preview.Errors) != 1 || preview.Errors[0].Line != 4 {
		t.Fatalf("unexpected preview %+v", preview)
	}
	readAPIResponse(t, post("/place-imports", "invalid-data-key", bad), http.StatusUnprocessableEntity, nil)
	count(3)

	const key = "request-key-level8"
	var first, retried PlaceImportJob
	readAPIResponse(t, post("/place-imports", key, good), http.StatusAccepted, &first)
	readAPIResponse(t, post("/place-imports", key, good), http.StatusAccepted, &retried)
	if first.Id != retried.Id || first.Total != 1 || first.Status != Queued {
		t.Fatalf("unexpected receipt %+v versus %+v", first, retried)
	}
	requireAPIError(t, post("/place-imports", key, good+"別の拠点,nature,1,1,\n"), http.StatusConflict, IMPORTKEYCONFLICT)
	if _, err := db.Exec("UPDATE place_import_jobs SET status = 'running' WHERE id = ?", first.Id); err != nil {
		t.Fatal(err)
	}
	// A new worker resumes a job left running at shutdown.
	ctx, cancel := context.WithCancel(t.Context())
	stopped := make(chan struct{})
	go func() { defer close(stopped); handler.imports.run(ctx) }()
	path := fmt.Sprintf("/place-imports/%d", first.Id)
	for deadline := time.Now().Add(3 * time.Second); ; {
		readAPIResponse(t, get(path), http.StatusOK, &retried)
		if retried.Status == Completed {
			break
		}
		if time.Now().After(deadline) {
			cancel()
			<-stopped
			t.Fatalf("job did not recover: %+v", retried)
		}
		time.Sleep(10 * time.Millisecond)
	}
	cancel()
	<-stopped
	if retried.Inserted != 1 {
		t.Fatalf("unexpected inserted count: %+v", retried)
	}
	readAPIResponse(t, post("/place-imports", key, good), http.StatusAccepted, &retried)
	if handler.imports.processImport(t.Context()) {
		t.Fatal("a repeated receipt queued another job")
	}
	count(4)

	exported := get("/places.csv")
	if exported.Code != http.StatusOK || !strings.Contains(exported.Body.String(), "'=演習,拠点") {
		t.Fatalf("unexpected CSV export: %s", exported.Body)
	}
	roundTrip := previewPlaceCSV(exported.Body.String())
	if len(roundTrip.Errors) != 0 || len(roundTrip.Rows) != 4 ||
		roundTrip.Rows[3].Name != "=演習,拠点" || roundTrip.Rows[3].Memo != "複数\n行" {
		t.Fatalf("the exported CSV did not round-trip: %+v", roundTrip)
	}

	if _, err := db.Exec(`CREATE TRIGGER reject_import BEFORE INSERT ON places WHEN NEW.name = '失敗'
		BEGIN SELECT RAISE(ABORT, 'import fixture'); END`); err != nil {
		t.Fatal(err)
	}
	var failed PlaceImportJob
	readAPIResponse(t, post("/place-imports", "transaction-check", header+"成功,nature,1,1,\n失敗,food,1,1,\n"), http.StatusAccepted, &failed)
	if !handler.imports.processImport(t.Context()) {
		t.Fatal("job was not processed")
	}
	readAPIResponse(t, get(fmt.Sprintf("/place-imports/%d", failed.Id)), http.StatusOK, &failed)
	if failed.Status != Failed || failed.Inserted != 0 {
		t.Fatalf("unexpected failed job %+v", failed)
	}
	count(4)
}
