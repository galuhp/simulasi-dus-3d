package db

import (
	"context"
	"database/sql"
	"embed"
	"fmt"

	"github.com/pressly/goose/v3"
)

//go:embed migrations/*.sql
var embedMigrations embed.FS

func RunMigrations(db *sql.DB) error {
	goose.SetBaseFS(embedMigrations)
	if err := goose.SetDialect("mysql"); err != nil {
		return fmt.Errorf("goose dialect: %w", err)
	}
	if err := goose.Up(db, "migrations"); err != nil {
		return fmt.Errorf("goose up: %w", err)
	}
	return nil
}

type BoxModel struct {
	ID          int     `json:"id"`
	Code        string  `json:"code"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	MinP        float64 `json:"min_p"`
	MaxP        float64 `json:"max_p"`
	MinL        float64 `json:"min_l"`
	MaxL        float64 `json:"max_l"`
	MinT        float64 `json:"min_t"`
	MaxT        float64 `json:"max_t"`
	NeedsGlue   bool    `json:"needs_glue"`
}

type Material struct {
	ID          int     `json:"id"`
	Code        string  `json:"code"`
	Name        string  `json:"name"`
	Gramasi     int     `json:"gramasi"`
	ThicknessMm float64 `json:"thickness_mm"`
}

type PlanoSize struct {
	ID       int     `json:"id"`
	Name     string  `json:"name"`
	WidthCm  float64 `json:"width_cm"`
	HeightCm float64 `json:"height_cm"`
}

type MaterialPlanoPrice struct {
	MaterialID    int     `json:"material_id"`
	PlanoID       int     `json:"plano_id"`
	PricePerSheet float64 `json:"price_per_sheet"`
}

type PrintRate struct {
	ID           int     `json:"id"`
	Code         string  `json:"code"`
	Name         string  `json:"name"`
	SetupCost    float64 `json:"setup_cost"`
	RatePerSheet float64 `json:"rate_per_sheet"`
}

type FinishingRate struct {
	ID       int     `json:"id"`
	Code     string  `json:"code"`
	Name     string  `json:"name"`
	UnitType string  `json:"unit_type"`
	Rate     float64 `json:"rate"`
}

type PricingSettings struct {
	MarginPct          float64 `json:"margin_pct"`
	WastePct           float64 `json:"waste_pct"`
	GripperCm          float64 `json:"gripper_cm"`
	KerfCm             float64 `json:"kerf_cm"`
	DieCutBaseCost     float64 `json:"die_cut_base_cost"`
	DieCutRatePerSheet float64 `json:"die_cut_rate_per_sheet"`
	GlueFoldRatePerPcs float64 `json:"glue_fold_rate_per_pcs"`
}

type Catalog struct {
	BoxModels           []BoxModel           `json:"box_models"`
	Materials           []Material           `json:"materials"`
	PlanoSizes          []PlanoSize          `json:"plano_sizes"`
	MaterialPlanoPrices []MaterialPlanoPrice `json:"material_plano_prices"`
	PrintRates          []PrintRate          `json:"print_rates"`
	FinishingRates      []FinishingRate      `json:"finishing_rates"`
	PricingSettings     PricingSettings      `json:"pricing_settings"`
}

func GetCatalog(ctx context.Context, db *sql.DB) (*Catalog, error) {
	cat := &Catalog{}

	rows, err := db.QueryContext(ctx, `SELECT id, code, name, COALESCE(description,''), min_p, max_p, min_l, max_l, min_t, max_t, needs_glue FROM box_models WHERE active=1 ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var m BoxModel
		if err := rows.Scan(&m.ID, &m.Code, &m.Name, &m.Description, &m.MinP, &m.MaxP, &m.MinL, &m.MaxL, &m.MinT, &m.MaxT, &m.NeedsGlue); err != nil {
			return nil, err
		}
		cat.BoxModels = append(cat.BoxModels, m)
	}

	mRows, err := db.QueryContext(ctx, `SELECT id, code, name, gramasi, thickness_mm FROM materials WHERE active=1 ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer mRows.Close()
	for mRows.Next() {
		var m Material
		if err := mRows.Scan(&m.ID, &m.Code, &m.Name, &m.Gramasi, &m.ThicknessMm); err != nil {
			return nil, err
		}
		cat.Materials = append(cat.Materials, m)
	}

	pRows, err := db.QueryContext(ctx, `SELECT id, name, width_cm, height_cm FROM plano_sizes WHERE active=1 ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer pRows.Close()
	for pRows.Next() {
		var p PlanoSize
		if err := pRows.Scan(&p.ID, &p.Name, &p.WidthCm, &p.HeightCm); err != nil {
			return nil, err
		}
		cat.PlanoSizes = append(cat.PlanoSizes, p)
	}

	mpRows, err := db.QueryContext(ctx, `SELECT material_id, plano_id, price_per_sheet FROM material_plano_prices`)
	if err != nil {
		return nil, err
	}
	defer mpRows.Close()
	for mpRows.Next() {
		var mp MaterialPlanoPrice
		if err := mpRows.Scan(&mp.MaterialID, &mp.PlanoID, &mp.PricePerSheet); err != nil {
			return nil, err
		}
		cat.MaterialPlanoPrices = append(cat.MaterialPlanoPrices, mp)
	}

	prRows, err := db.QueryContext(ctx, `SELECT id, code, name, setup_cost, rate_per_sheet FROM print_rates WHERE active=1 ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer prRows.Close()
	for prRows.Next() {
		var pr PrintRate
		if err := prRows.Scan(&pr.ID, &pr.Code, &pr.Name, &pr.SetupCost, &pr.RatePerSheet); err != nil {
			return nil, err
		}
		cat.PrintRates = append(cat.PrintRates, pr)
	}

	fRows, err := db.QueryContext(ctx, `SELECT id, code, name, unit_type, rate FROM finishing_rates WHERE active=1 ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer fRows.Close()
	for fRows.Next() {
		var f FinishingRate
		if err := fRows.Scan(&f.ID, &f.Code, &f.Name, &f.UnitType, &f.Rate); err != nil {
			return nil, err
		}
		cat.FinishingRates = append(cat.FinishingRates, f)
	}

	err = db.QueryRowContext(ctx, `SELECT margin_pct, waste_pct, gripper_cm, kerf_cm, die_cut_base_cost, die_cut_rate_per_sheet, glue_fold_rate_per_pcs FROM pricing_settings WHERE id=1`).
		Scan(&cat.PricingSettings.MarginPct, &cat.PricingSettings.WastePct, &cat.PricingSettings.GripperCm, &cat.PricingSettings.KerfCm, &cat.PricingSettings.DieCutBaseCost, &cat.PricingSettings.DieCutRatePerSheet, &cat.PricingSettings.GlueFoldRatePerPcs)
	if err != nil {
		return nil, err
	}

	return cat, nil
}
