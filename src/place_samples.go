package main

import (
	"context"
	"database/sql"
	"fmt"
)

func seedSearchPlaces(ctx context.Context, tx *sql.Tx) error {
	cities := []struct {
		name                string
		longitude, latitude float64
	}{
		{"ベルリン", 13.38, 52.52}, {"東京", 139.69, 35.69}, {"台北", 121.52, 25.08},
		{"ニューヨーク", -74.01, 40.71}, {"スバ", 178.45, -18.14}, {"トンガ", -175.20, -21.13},
	}
	categories := []Category{Sightseeing, Nature, Food}
	insert, err := tx.PrepareContext(ctx, "INSERT INTO places (name, category, longitude, latitude, memo) VALUES (?, ?, ?, ?, ?)")
	if err != nil {
		return err
	}
	defer insert.Close()
	for _, city := range cities {
		for row := range 20 {
			for col := range 20 {
				id := row*20 + col
				name := fmt.Sprintf("%sの演習拠点 %03d", city.name, id+1)
				if _, err := insert.ExecContext(ctx, name, categories[id%len(categories)],
					city.longitude+float64(col-10)*0.018, city.latitude+float64(row-10)*0.015, "レベル7の検索用サンプル"); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
