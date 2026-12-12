package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"
)

type placeImportAPI struct {
	db     *sql.DB
	events *eventHub
	wake   chan struct{}
}

const importJobColumns = "id, status, total, inserted, message"

func scanImportJob(row rowScanner) (PlaceImportJob, error) {
	var job PlaceImportJob
	err := row.Scan(&job.Id, &job.Status, &job.Total, &job.Inserted, &job.Message)
	return job, err
}

func (api *placeImportAPI) ValidatePlaceImport(w http.ResponseWriter, r *http.Request) {
	if !requireAdmin(w, r) {
		return
	}
	var input PlaceImportInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		badRequest(w, invalidJSONBody)
		return
	}
	writeJSON(w, http.StatusOK, previewPlaceCSV(input.Csv))
}

func (api *placeImportAPI) StartPlaceImport(w http.ResponseWriter, r *http.Request, params StartPlaceImportParams) {
	if !requireAdmin(w, r) {
		return
	}
	var input PlaceImportInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		badRequest(w, invalidJSONBody)
		return
	}
	ctx := r.Context()
	owner := requestSession(r).user.Id
	key := params.IdempotencyKey
	hash := sha256.Sum256([]byte(input.Csv))
	tx, err := api.db.BeginTx(ctx, nil)
	if err != nil {
		databaseError(w, err)
		return
	}
	defer tx.Rollback()

	// 受付キーを保存してから応答するので、応答が失われても同じジョブを返せる。
	var job PlaceImportJob
	var savedHash []byte
	err = tx.QueryRowContext(ctx, "SELECT "+importJobColumns+
		", input_hash FROM place_import_jobs WHERE owner_id = ? AND request_key = ?", owner, key).
		Scan(&job.Id, &job.Status, &job.Total, &job.Inserted, &job.Message, &savedHash)
	switch {
	case err == nil:
		if !bytes.Equal(hash[:], savedHash) {
			writeJSON(w, http.StatusConflict, Error{Code: IMPORTKEYCONFLICT, Message: "この受付キーは別のCSVで使われています。"})
			return
		}
	case errors.Is(err, sql.ErrNoRows):
		preview := previewPlaceCSV(input.Csv)
		if len(preview.Errors) > 0 {
			writeJSON(w, http.StatusUnprocessableEntity, preview)
			return
		}
		data, err := json.Marshal(preview.Rows)
		if err != nil {
			databaseError(w, err)
			return
		}
		job, err = scanImportJob(tx.QueryRowContext(ctx, `
			INSERT INTO place_import_jobs(owner_id, request_key, input_hash, rows_json, total)
			VALUES (?, ?, ?, ?, ?) RETURNING `+importJobColumns,
			owner, key, hash[:], string(data), len(preview.Rows)))
		if err != nil {
			databaseError(w, err)
			return
		}
	default:
		databaseError(w, err)
		return
	}
	if err := tx.Commit(); err != nil {
		databaseError(w, err)
		return
	}
	select {
	case api.wake <- struct{}{}:
	default:
	}
	w.Header().Set("Location", fmt.Sprintf("/api/place-imports/%d", job.Id))
	writeJSON(w, http.StatusAccepted, job)
}

func (api *placeImportAPI) GetPlaceImport(w http.ResponseWriter, r *http.Request, id int32) {
	if !requireAdmin(w, r) {
		return
	}
	job, err := scanImportJob(api.db.QueryRowContext(r.Context(), "SELECT "+importJobColumns+
		" FROM place_import_jobs WHERE id = ? AND owner_id = ?", id, requestSession(r).user.Id))
	if errors.Is(err, sql.ErrNoRows) {
		writeJSON(w, http.StatusNotFound, Error{Code: IMPORTNOTFOUND, Message: "登録ジョブが見つかりません。"})
		return
	}
	if err != nil {
		databaseError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, job)
}

func (api *placeImportAPI) ListPlaceImports(w http.ResponseWriter, r *http.Request) {
	if !requireAdmin(w, r) {
		return
	}
	rows, err := api.db.QueryContext(r.Context(), "SELECT "+importJobColumns+
		" FROM place_import_jobs WHERE owner_id = ? ORDER BY id DESC LIMIT 20", requestSession(r).user.Id)
	if err != nil {
		databaseError(w, err)
		return
	}
	defer rows.Close()
	jobs := []PlaceImportJob{}
	for rows.Next() {
		job, err := scanImportJob(rows)
		if err != nil {
			databaseError(w, err)
			return
		}
		jobs = append(jobs, job)
	}
	if err := rows.Err(); err != nil {
		databaseError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, jobs)
}

func (api *placeImportAPI) run(ctx context.Context) {
	// 登録と完了記録は同じトランザクションにあるため、途中終了したジョブを再開できる。
	if _, err := api.db.ExecContext(ctx, "UPDATE place_import_jobs SET status = 'queued' WHERE status = 'running'"); err != nil {
		log.Printf("recover place imports: %v", err)
		return
	}
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for ctx.Err() == nil {
		for ctx.Err() == nil && api.processImport(ctx) {
		}
		select {
		case <-api.wake:
		case <-ticker.C:
		case <-ctx.Done():
			return
		}
	}
}

func (api *placeImportAPI) processImport(ctx context.Context) bool {
	var id int32
	var owner UserId
	var payload string
	err := api.db.QueryRowContext(ctx, `
		UPDATE place_import_jobs SET status = 'running'
		WHERE id = (SELECT id FROM place_import_jobs WHERE status = 'queued' ORDER BY id LIMIT 1)
		RETURNING id, owner_id, rows_json
	`).Scan(&id, &owner, &payload)
	if errors.Is(err, sql.ErrNoRows) {
		return false
	}
	if err != nil {
		if ctx.Err() == nil {
			log.Printf("claim place import: %v", err)
		}
		return false
	}
	event := changeEvent{kind: placeImportUpdated, resourceID: id, creatorID: owner}
	api.events.publish(event)
	if err := api.commitImport(ctx, id, payload); err != nil {
		if ctx.Err() != nil {
			return false
		}
		log.Printf("place import %d: %v", id, err)
		if _, err := api.db.ExecContext(ctx, `
			UPDATE place_import_jobs SET status = 'failed', rows_json = '',
				message = '拠点を登録できませんでした。', inserted = 0 WHERE id = ? AND status = 'running'
		`, id); err != nil {
			log.Printf("mark place import %d failed: %v", id, err)
			return false
		}
	}
	api.events.publish(event)
	return true
}

func (api *placeImportAPI) commitImport(ctx context.Context, id int32, payload string) error {
	var rows []PlaceImportRow
	if err := json.Unmarshal([]byte(payload), &rows); err != nil {
		return err
	}
	tx, err := api.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	insert, err := tx.PrepareContext(ctx, insertPlaceSQL)
	if err != nil {
		return err
	}
	defer insert.Close()
	for _, row := range rows {
		if _, err := insert.ExecContext(ctx, row.Name, row.Category, row.Longitude, row.Latitude, row.Memo); err != nil {
			return err
		}
	}
	result, err := tx.ExecContext(ctx, `
		UPDATE place_import_jobs SET status = 'completed', inserted = ?, rows_json = ''
		WHERE id = ? AND status = 'running'
	`, len(rows), id)
	if err != nil {
		return err
	}
	if count, err := result.RowsAffected(); err != nil || count != 1 {
		return fmt.Errorf("complete import %d: updated %d jobs (%v)", id, count, err)
	}
	return tx.Commit()
}
