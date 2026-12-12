package main

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

var placeCSVHeader = []string{"name", "category", "longitude", "latitude", "memo"}

const maxPlaceCSVBytes = 512 * 1024
const maxPlaceCSVRows = 1000

func previewPlaceCSV(input string) PlaceImportPreview {
	preview := PlaceImportPreview{Rows: []PlaceImportRow{}, Errors: []PlaceImportError{}}
	addError := func(line int, message string) {
		preview.Errors = append(preview.Errors, PlaceImportError{Line: line, Message: message})
	}
	if len(input) > maxPlaceCSVBytes || !utf8.ValidString(input) {
		addError(1, "512 KiB以下のUTF-8 CSVを指定してください。")
		return preview
	}
	reader := csv.NewReader(strings.NewReader(strings.TrimPrefix(input, "\uFEFF")))
	reader.FieldsPerRecord = -1
	header, err := reader.Read()
	if err != nil || !slices.Equal(header, placeCSVHeader) {
		addError(1, "ヘッダーを name,category,longitude,latitude,memo の順で指定してください。")
		return preview
	}
	for count := 0; ; count++ {
		record, err := reader.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			var parseError *csv.ParseError
			if errors.As(err, &parseError) {
				addError(parseError.StartLine, "CSVの引用符または区切りを確認してください。")
			} else {
				addError(1, "CSVを読み取れませんでした。")
			}
			break
		}
		line, _ := reader.FieldPos(0)
		if count == maxPlaceCSVRows {
			addError(line, "一度に登録できるデータは1000行までです。")
			break
		}
		row, message := parsePlaceCSVRow(record)
		if message != "" {
			addError(line, message)
			continue
		}
		row.Line = line
		preview.Rows = append(preview.Rows, row)
	}
	if len(preview.Rows) == 0 && len(preview.Errors) == 0 {
		addError(1, "登録するデータ行を追加してください。")
	}
	return preview
}

func parsePlaceCSVRow(record []string) (PlaceImportRow, string) {
	var row PlaceImportRow
	if len(record) != len(placeCSVHeader) {
		return row, "各行に5列を指定してください。"
	}
	row.Name = fromSpreadsheetText(record[0])
	row.Category = Category(strings.TrimSpace(record[1]))
	row.Memo = fromSpreadsheetText(record[4])
	var reasons []string
	if strings.TrimSpace(row.Name) == "" || utf8.RuneCountInString(row.Name) > 80 {
		reasons = append(reasons, "name は空白以外を含む80文字以内")
	}
	if row.Category != Sightseeing && row.Category != Nature && row.Category != Food {
		reasons = append(reasons, "category は sightseeing、nature または food")
	}
	row.Longitude, row.Latitude = csvCoordinate(record[2], 180), csvCoordinate(record[3], 85.051129)
	if math.IsNaN(row.Longitude) {
		reasons = append(reasons, "longitude は -180〜180")
	}
	if math.IsNaN(row.Latitude) {
		reasons = append(reasons, "latitude は -85.051129〜85.051129")
	}
	if utf8.RuneCountInString(row.Memo) > 500 {
		reasons = append(reasons, "memo は500文字以内")
	}
	return row, strings.Join(reasons, "、")
}

func csvCoordinate(text string, limit float64) float64 {
	value, err := strconv.ParseFloat(strings.TrimSpace(text), 64)
	if err != nil || math.Abs(value) > limit {
		return math.NaN()
	}
	return value
}

// Excelなどで数式として解釈される先頭文字を、CSV出力ではテキストとして扱わせる。
func spreadsheetText(text string) string {
	trimmed := strings.TrimLeft(text, " \t\r\n")
	if strings.HasPrefix(text, "'") || trimmed != "" && strings.ContainsRune("=+-@", rune(trimmed[0])) {
		return "'" + text
	}
	return text
}

func fromSpreadsheetText(text string) string {
	if original, escaped := strings.CutPrefix(text, "'"); escaped && spreadsheetText(original) == text {
		return original
	}
	return text
}

func (api placeImportAPI) ExportPlaces(w http.ResponseWriter, r *http.Request) {
	if !requireAdmin(w, r) {
		return
	}
	rows, err := api.db.QueryContext(r.Context(), "SELECT name, category, longitude, latitude, memo FROM places ORDER BY id")
	if err != nil {
		databaseError(w, err)
		return
	}
	defer rows.Close()

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="places.csv"`)
	if _, err := fmt.Fprint(w, "\uFEFF"); err != nil {
		return
	}
	writer := csv.NewWriter(w)
	if err := writer.Write(placeCSVHeader); err != nil {
		return
	}
	for rows.Next() {
		var place PlaceInput
		if err := rows.Scan(&place.Name, &place.Category, &place.Longitude, &place.Latitude, &place.Memo); err != nil {
			return
		}
		if err := writer.Write([]string{
			spreadsheetText(place.Name), string(place.Category), strconv.FormatFloat(place.Longitude, 'f', -1, 64),
			strconv.FormatFloat(place.Latitude, 'f', -1, 64), spreadsheetText(place.Memo),
		}); err != nil {
			return
		}
	}
	writer.Flush()
}
