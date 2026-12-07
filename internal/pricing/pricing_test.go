package pricing

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

type nestingCase struct {
	Name     string        `json:"name"`
	Input    NestingInput  `json:"input"`
	Expected NestingResult `json:"expected"`
}

type pricingCase struct {
	Name     string        `json:"name"`
	Input    PricingInput  `json:"input"`
	Expected PricingResult `json:"expected"`
}

func TestNestingFromTestdata(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "testdata", "nesting_cases.json"))
	if err != nil {
		t.Fatalf("read testdata: %v", err)
	}
	var cases []nestingCase
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			got := CalculateNesting(tc.Input)
			if got.Up != tc.Expected.Up || got.Cols != tc.Expected.Cols || got.Rows != tc.Expected.Rows || got.Rotated != tc.Expected.Rotated || got.EfficiencyPct != tc.Expected.EfficiencyPct {
				t.Fatalf("got %+v, want %+v", got, tc.Expected)
			}
		})
	}
}

func TestPricingFromTestdata(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "testdata", "pricing_cases.json"))
	if err != nil {
		t.Fatalf("read testdata: %v", err)
	}
	var cases []pricingCase
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			got := CalculatePrice(tc.Input)
			if got.SheetsNeeded != tc.Expected.SheetsNeeded || got.TotalPrice != tc.Expected.TotalPrice || got.PricePerPcs != tc.Expected.PricePerPcs {
				t.Fatalf("got %+v, want %+v", got, tc.Expected)
			}
		})
	}
}
