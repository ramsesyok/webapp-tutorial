package main

import (
	"context"
	"database/sql"
	"math"
	"net/http"
	"strconv"
	"strings"
)

type placeSearch struct {
	conditions []string
	args       []any
}

func (search *placeSearch) add(condition string, args ...any) {
	search.conditions = append(search.conditions, condition)
	search.args = append(search.args, args...)
}

func (search placeSearch) where() string {
	if len(search.conditions) == 0 {
		return ""
	}
	return " WHERE " + strings.Join(search.conditions, " AND ")
}

func searchPlaces(user User, q *string, category *Category) placeSearch {
	var search placeSearch
	if user.Role != Admin {
		search.add("assignee_id = ?", user.Id)
	}
	if category != nil {
		search.add("category = ?", *category)
	}
	if q != nil && strings.TrimSpace(*q) != "" {
		// instr treats % literally, while lower folds ASCII as in earlier levels.
		keyword := strings.TrimSpace(*q)
		search.add("(instr(lower(name), lower(?)) > 0 OR instr(lower(memo), lower(?)) > 0)", keyword, keyword)
	}
	return search
}

func (api placeAPI) ListPlaces(w http.ResponseWriter, r *http.Request, params ListPlacesParams) {
	page, pageSize := 1, 20
	if params.Page != nil {
		page = *params.Page
	}
	if params.PageSize != nil {
		pageSize = *params.PageSize
	}
	search := searchPlaces(requestSession(r).user, params.Q, params.Category)
	if params.AssigneeId != nil {
		search.add("assignee_id = ?", *params.AssigneeId)
	}
	ctx := r.Context()
	tx, err := api.db.BeginTx(ctx, nil)
	if err != nil {
		databaseError(w, err)
		return
	}
	defer tx.Rollback()
	// 総件数とページを、同じ検索条件とSQLiteの同じ読み取り時点で取得する。
	var total int
	if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM places"+search.where(), search.args...).Scan(&total); err != nil {
		databaseError(w, err)
		return
	}
	items, err := queryPlaceSummaries(ctx, tx, search.where()+" ORDER BY id LIMIT ? OFFSET ?",
		append(search.args, pageSize, int64(page-1)*int64(pageSize))...)
	if err != nil {
		databaseError(w, err)
		return
	}
	if err := tx.Commit(); err != nil {
		databaseError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, PlacePage{Items: items, Page: page, PageSize: pageSize, Total: total})
}

func (api placeAPI) ListPlacePins(w http.ResponseWriter, r *http.Request, params ListPlacePinsParams) {
	bounds, ok := parsePlaceBounds(params.Bbox)
	if !ok {
		badRequest(w, "bbox に西経度,南緯度,東経度,北緯度を指定してください。")
		return
	}
	west, south, east, north := bounds[0], bounds[1], bounds[2], bounds[3]
	search := searchPlaces(requestSession(r).user, params.Q, params.Category)
	search.add("latitude BETWEEN ? AND ?", south, north)
	if west <= east {
		search.add("longitude BETWEEN ? AND ?", west, east)
	} else {
		// 日付変更線をまたぐ範囲は、180度の両側を検索する。
		search.add("(longitude >= ? OR longitude <= ?)", west, east)
	}
	items, err := queryPlaceSummaries(r.Context(), api.db, search.where()+" ORDER BY id", search.args...)
	if err != nil {
		databaseError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func parsePlaceBounds(bbox string) ([4]float64, bool) {
	var bounds [4]float64
	parts := strings.Split(bbox, ",")
	if len(parts) != len(bounds) {
		return bounds, false
	}
	limits := [4]float64{180, 85.051129, 180, 85.051129}
	for i, part := range parts {
		value, err := strconv.ParseFloat(part, 64)
		if err != nil || math.IsNaN(value) || math.Abs(value) > limits[i] {
			return bounds, false
		}
		bounds[i] = value
	}
	return bounds, bounds[1] <= bounds[3]
}

type rowsQuerier interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

func queryPlaceSummaries(ctx context.Context, db rowsQuerier, suffix string, args ...any) ([]PlaceSummary, error) {
	rows, err := db.QueryContext(ctx,
		"SELECT id, name, category, longitude, latitude, assignee_id FROM places"+suffix, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	places := []PlaceSummary{}
	for rows.Next() {
		var place PlaceSummary
		if err := rows.Scan(&place.Id, &place.Name, &place.Category, &place.Longitude, &place.Latitude, &place.AssigneeId); err != nil {
			return nil, err
		}
		places = append(places, place)
	}
	return places, rows.Err()
}
