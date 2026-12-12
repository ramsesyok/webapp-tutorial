package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
)

type routePlanAPI struct {
	db     *sql.DB
	events *eventHub
}

type storedRoutePlan struct {
	summary RoutePlanSummary
	version int64
}

func (plan storedRoutePlan) etag() string {
	return fmt.Sprintf(`"route-plan-%d-v%d"`, plan.summary.Id, plan.version)
}

func canViewRoutePlan(user User, plan storedRoutePlan) bool {
	return user.Role == Admin || user.Id == plan.summary.CreatorId
}

func (api routePlanAPI) ListRoutePlans(w http.ResponseWriter, r *http.Request) {
	user := requestSession(r).user
	rows, err := api.db.QueryContext(r.Context(), `
		SELECT id, name, creator_id, status FROM route_plans
		WHERE (? OR creator_id = ?) ORDER BY id
	`, user.Role == Admin, user.Id)
	if err != nil {
		databaseError(w, err)
		return
	}
	defer rows.Close()

	plans := []RoutePlanSummary{}
	for rows.Next() {
		var plan RoutePlanSummary
		if err := rows.Scan(&plan.Id, &plan.Name, &plan.CreatorId, &plan.Status); err != nil {
			databaseError(w, err)
			return
		}
		plans = append(plans, plan)
	}
	if err := rows.Err(); err != nil {
		databaseError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, plans)
}

func (api routePlanAPI) GetRoutePlan(w http.ResponseWriter, r *http.Request, id RoutePlanId) {
	ctx := r.Context()
	tx, err := api.db.BeginTx(ctx, nil)
	if err != nil {
		databaseError(w, err)
		return
	}
	defer tx.Rollback()

	plan, err := readRoutePlan(ctx, tx, id)
	if err != nil {
		routePlanReadError(w, err)
		return
	}
	user := requestSession(r).user
	if !canViewRoutePlan(user, plan) {
		forbidden(w)
		return
	}
	finishRoutePlan(w, ctx, tx, http.StatusOK, plan)
}

func (api routePlanAPI) CreateRoutePlan(w http.ResponseWriter, r *http.Request) {
	input, ok := readRoutePlanInput(w, r)
	if !ok {
		return
	}
	tx, ok := api.beginRoutePlanWrite(w, r)
	if !ok {
		return
	}
	defer tx.Rollback()

	if !validateRoutePlanPlaces(w, r.Context(), tx, requestSession(r).user, input.PlaceIds) {
		return
	}
	ctx := r.Context()
	plan, err := scanRoutePlan(tx.QueryRowContext(ctx, `
		INSERT INTO route_plans (name, creator_id) VALUES (?, ?)
		RETURNING id, name, creator_id, status, version
	`, input.Name, requestSession(r).user.Id))
	if err != nil {
		databaseError(w, err)
		return
	}
	if err := replaceRoutePlanStops(ctx, tx, plan.summary.Id, input.PlaceIds); err != nil {
		databaseError(w, err)
		return
	}
	finishRoutePlan(w, ctx, tx, http.StatusCreated, plan)
}

func (api routePlanAPI) UpdateRoutePlan(w http.ResponseWriter, r *http.Request, id RoutePlanId, params UpdateRoutePlanParams) {
	input, ok := readRoutePlanInput(w, r)
	if !ok {
		return
	}
	tx, ok := api.beginRoutePlanWrite(w, r)
	if !ok {
		return
	}
	defer tx.Rollback()

	plan, ok := routePlanForChange(w, r, tx, id, params.IfMatch, Draft, true)
	if !ok {
		return
	}
	ctx := r.Context()
	creator, err := routePlanCreator(ctx, tx, plan)
	if err != nil {
		databaseError(w, err)
		return
	}
	if !validateRoutePlanPlaces(w, ctx, tx, creator, input.PlaceIds) {
		return
	}
	saved, err := scanRoutePlan(tx.QueryRowContext(ctx, `
		UPDATE route_plans SET name = ?, version = version + 1
		WHERE id = ? AND version = ?
		RETURNING id, name, creator_id, status, version
	`, input.Name, id, plan.version))
	if !routePlanSaveSucceeded(w, err) {
		return
	}
	// 計画の版と訪問順をまとめて確定し、並べ替えの途中状態が見えないようにする。
	if err := replaceRoutePlanStops(ctx, tx, id, input.PlaceIds); err != nil {
		databaseError(w, err)
		return
	}
	finishRoutePlan(w, ctx, tx, http.StatusOK, saved)
}

func (api routePlanAPI) SubmitRoutePlan(w http.ResponseWriter, r *http.Request, id RoutePlanId, params SubmitRoutePlanParams) {
	api.changeRoutePlanStatus(w, r, id, params.IfMatch, Draft, Submitted)
}

func (api routePlanAPI) ApproveRoutePlan(w http.ResponseWriter, r *http.Request, id RoutePlanId, params ApproveRoutePlanParams) {
	api.changeRoutePlanStatus(w, r, id, params.IfMatch, Submitted, Approved)
}

func (api routePlanAPI) ReturnRoutePlan(w http.ResponseWriter, r *http.Request, id RoutePlanId, params ReturnRoutePlanParams) {
	api.changeRoutePlanStatus(w, r, id, params.IfMatch, Submitted, Draft)
}

func (api routePlanAPI) changeRoutePlanStatus(w http.ResponseWriter, r *http.Request, id RoutePlanId, ifMatch string, from, to RoutePlanStatus) {
	tx, ok := api.beginRoutePlanWrite(w, r)
	if !ok {
		return
	}
	defer tx.Rollback()

	plan, ok := routePlanForChange(w, r, tx, id, ifMatch, from, false)
	if !ok {
		return
	}
	ctx := r.Context()
	if to == Submitted {
		placeIDs, err := readRoutePlanStops(ctx, tx, id)
		if err != nil {
			databaseError(w, err)
			return
		}
		if len(placeIDs) < 2 {
			invalidInputField(w, "placeIds", "訪問先を2件以上選んでください。")
			return
		}
		// 下書きを保存してから申請するまでの間に、拠点の担当が変更されることがある。
		if !validateRoutePlanPlaces(w, ctx, tx, requestSession(r).user, placeIDs) {
			return
		}
	}

	saved, err := scanRoutePlan(tx.QueryRowContext(ctx, `
		UPDATE route_plans SET status = ?, version = version + 1
		WHERE id = ? AND version = ?
		RETURNING id, name, creator_id, status, version
	`, to, id, plan.version))
	if !routePlanSaveSucceeded(w, err) {
		return
	}
	// 状態と監査履歴を同時に確定し、成功した操作だけを履歴に残す。
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO audit_history (route_plan_id, previous_status, new_status, actor_id, changed_at)
		VALUES (?, ?, ?, ?, ?)
	`, id, from, to, requestSession(r).user.Id, time.Now().UTC().Format(time.RFC3339Nano)); err != nil {
		databaseError(w, err)
		return
	}
	detail, err := commitRoutePlan(ctx, tx, saved)
	if err != nil {
		databaseError(w, err)
		return
	}
	switch to {
	case Approved:
		api.events.publish(changeEvent{kind: routePlanApproved, resourceID: id, creatorID: saved.summary.CreatorId})
	case Draft:
		api.events.publish(changeEvent{kind: routePlanReturned, resourceID: id, creatorID: saved.summary.CreatorId})
	}
	writeRoutePlan(w, http.StatusOK, saved, detail)
}

func (api routePlanAPI) beginRoutePlanWrite(w http.ResponseWriter, r *http.Request) (*sql.Tx, bool) {
	ctx := r.Context()
	tx, err := api.db.BeginTx(ctx, nil)
	if err != nil {
		databaseError(w, err)
		return nil, false
	}
	// 認証の直後にログアウトや無効化が起こっても、失効したセッションで更新しない。
	session := requestSession(r)
	var active bool
	err = tx.QueryRowContext(ctx, `
		SELECT EXISTS(SELECT 1 FROM sessions JOIN users ON users.id = sessions.user_id
			WHERE sessions.token_hash = ? AND sessions.expires_at > ? AND users.active = 1)
	`, session.tokenHash[:], time.Now().Unix()).Scan(&active)
	if err == nil && active {
		return tx, true
	}
	tx.Rollback()
	if err != nil {
		databaseError(w, err)
	} else {
		unauthenticated(w)
	}
	return nil, false
}

func routePlanForChange(w http.ResponseWriter, r *http.Request, tx *sql.Tx, id RoutePlanId, ifMatch string, requiredStatus RoutePlanStatus, sharedEdit bool) (storedRoutePlan, bool) {
	user := requestSession(r).user
	if requiredStatus == Submitted && !requireAdmin(w, r) {
		return storedRoutePlan{}, false
	}
	plan, err := readRoutePlan(r.Context(), tx, id)
	if err != nil {
		routePlanReadError(w, err)
		return storedRoutePlan{}, false
	}
	if requiredStatus == Draft && user.Id != plan.summary.CreatorId && !(sharedEdit && user.Role == Admin) {
		forbidden(w)
		return storedRoutePlan{}, false
	}
	if ifMatch != plan.etag() {
		routePlanVersionMismatch(w)
		return storedRoutePlan{}, false
	}
	if plan.summary.Status != requiredStatus {
		writeJSON(w, http.StatusConflict, Error{
			Code: RoutePlanStateConflict, Message: "現在の状態ではこの操作を実行できません。",
		})
		return storedRoutePlan{}, false
	}
	return plan, true
}

func readRoutePlanInput(w http.ResponseWriter, r *http.Request) (RoutePlanInput, bool) {
	var input RoutePlanInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		badRequest(w, invalidJSONBody)
		return RoutePlanInput{}, false
	}
	return input, true
}

func validateRoutePlanPlaces(w http.ResponseWriter, ctx context.Context, tx *sql.Tx, user User, ids []PlaceId) bool {
	for _, id := range ids {
		_, err := readPlaceForUser(ctx, tx, user, id)
		if errors.Is(err, sql.ErrNoRows) || errors.Is(err, errForbidden) {
			invalidInputField(w, "placeIds", "選択できない拠点が含まれています。")
			return false
		}
		if err != nil {
			databaseError(w, err)
			return false
		}
	}
	return true
}

func routePlanCreator(ctx context.Context, db rowQuerier, plan storedRoutePlan) (User, error) {
	creator := User{Id: plan.summary.CreatorId}
	err := db.QueryRowContext(ctx, "SELECT role FROM users WHERE id = ?", creator.Id).Scan(&creator.Role)
	return creator, err
}

func readRoutePlan(ctx context.Context, db rowQuerier, id RoutePlanId) (storedRoutePlan, error) {
	return scanRoutePlan(db.QueryRowContext(ctx, `
		SELECT id, name, creator_id, status, version FROM route_plans WHERE id = ?
	`, id))
}

func scanRoutePlan(row rowScanner) (storedRoutePlan, error) {
	var plan storedRoutePlan
	err := row.Scan(&plan.summary.Id, &plan.summary.Name, &plan.summary.CreatorId, &plan.summary.Status, &plan.version)
	return plan, err
}

func replaceRoutePlanStops(ctx context.Context, tx *sql.Tx, id RoutePlanId, placeIDs []PlaceId) error {
	if _, err := tx.ExecContext(ctx, "DELETE FROM route_plan_stops WHERE route_plan_id = ?", id); err != nil {
		return err
	}
	for position, placeID := range placeIDs {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO route_plan_stops (route_plan_id, position, place_id) VALUES (?, ?, ?)
		`, id, position, placeID); err != nil {
			return err
		}
	}
	return nil
}

func readRoutePlanStops(ctx context.Context, tx *sql.Tx, id RoutePlanId) ([]PlaceId, error) {
	rows, err := tx.QueryContext(ctx, `
		SELECT place_id FROM route_plan_stops WHERE route_plan_id = ? ORDER BY position
	`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	placeIDs := []PlaceId{}
	for rows.Next() {
		var placeID PlaceId
		if err := rows.Scan(&placeID); err != nil {
			return nil, err
		}
		placeIDs = append(placeIDs, placeID)
	}
	return placeIDs, rows.Err()
}

func readRoutePlanHistory(ctx context.Context, tx *sql.Tx, id RoutePlanId) ([]RoutePlanChange, error) {
	rows, err := tx.QueryContext(ctx, `
		SELECT history.previous_status, history.new_status, actor.login_id, history.changed_at
		FROM audit_history AS history JOIN users AS actor ON actor.id = history.actor_id
		WHERE history.route_plan_id = ? ORDER BY history.id DESC
	`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	history := []RoutePlanChange{}
	for rows.Next() {
		var change RoutePlanChange
		var changedAt string
		if err := rows.Scan(&change.PreviousStatus, &change.NewStatus, &change.ActorLoginId, &changedAt); err != nil {
			return nil, err
		}
		change.ChangedAt, err = time.Parse(time.RFC3339Nano, changedAt)
		if err != nil {
			return nil, err
		}
		history = append(history, change)
	}
	return history, rows.Err()
}

func finishRoutePlan(w http.ResponseWriter, ctx context.Context, tx *sql.Tx, status int, plan storedRoutePlan) {
	detail, err := commitRoutePlan(ctx, tx, plan)
	if err != nil {
		databaseError(w, err)
		return
	}
	writeRoutePlan(w, status, plan, detail)
}

func commitRoutePlan(ctx context.Context, tx *sql.Tx, plan storedRoutePlan) (RoutePlan, error) {
	id := plan.summary.Id
	placeIDs, err := readRoutePlanStops(ctx, tx, id)
	if err != nil {
		return RoutePlan{}, err
	}
	history, err := readRoutePlanHistory(ctx, tx, id)
	if err != nil {
		return RoutePlan{}, err
	}
	if err := tx.Commit(); err != nil {
		return RoutePlan{}, err
	}
	// 詳細の訪問順と履歴を、その版の計画と同じトランザクションから取得する。
	return RoutePlan{
		Id: id, Name: plan.summary.Name, CreatorId: plan.summary.CreatorId, Status: plan.summary.Status,
		PlaceIds: placeIDs, History: history,
	}, nil
}

func writeRoutePlan(w http.ResponseWriter, status int, plan storedRoutePlan, detail RoutePlan) {
	if status == http.StatusCreated {
		w.Header().Set("Location", fmt.Sprintf("/api/route-plans/%d", detail.Id))
	}
	w.Header().Set("ETag", plan.etag())
	writeJSON(w, status, detail)
}

func routePlanReadError(w http.ResponseWriter, err error) {
	if errors.Is(err, sql.ErrNoRows) {
		writeJSON(w, http.StatusNotFound, Error{
			Code: ROUTEPLANNOTFOUND, Message: "指定した巡回計画が見つかりません。",
		})
		return
	}
	databaseError(w, err)
}

func routePlanSaveSucceeded(w http.ResponseWriter, err error) bool {
	if errors.Is(err, sql.ErrNoRows) {
		routePlanVersionMismatch(w)
		return false
	}
	if err != nil {
		databaseError(w, err)
		return false
	}
	return true
}

func routePlanVersionMismatch(w http.ResponseWriter) {
	writeJSON(w, http.StatusPreconditionFailed, Error{
		Code: RoutePlanVersionMismatch, Message: "別の画面でこの巡回計画が更新されました。",
	})
}
