package main

import (
	"fmt"
	"math"
	"sort"
)

// Educational transparency explorer over data you supply. Not legal advice
// and not an official source: confirm figures in official budget records.

type BudgetItem struct {
	Area     string  `json:"area"`
	Planned  float64 `json:"planned"`
	Executed float64 `json:"executed"`
}
type Payload struct {
	Year  int          `json:"year"`
	Items []BudgetItem `json:"items"`
}
type AreaResult struct {
	Area         string  `json:"area"`
	Planned      float64 `json:"planned"`
	Executed     float64 `json:"executed"`
	ExecutionPct float64 `json:"execution_pct"`
	Flag         string  `json:"flag"`
}
type Report struct {
	Agent          string       `json:"agent"`
	Year           int          `json:"year"`
	Areas          int          `json:"areas"`
	TotalPlanned   float64      `json:"total_planned"`
	TotalExecuted  float64      `json:"total_executed"`
	ExecutionPct   float64      `json:"execution_pct"`
	FlaggedAreas   int          `json:"flagged_areas"`
	LowestArea     string       `json:"lowest_execution_area"`
	HighestArea    string       `json:"highest_execution_area"`
	ByArea         []AreaResult `json:"by_area"`
	Disclaimer     string       `json:"disclaimer"`
}

func DemoPayload() Payload {
	return Payload{Year: 2026, Items: []BudgetItem{
		{"Health", 1200000, 1140000}, {"Education", 950000, 902500},
		{"Transport", 600000, 318000}, {"Culture", 180000, 196200},
		{"Environment", 240000, 228000}, {"Security", 700000, 665000},
	}}
}

func Analyze(p Payload) (Report, error) {
	if len(p.Items) == 0 {
		return Report{}, fmt.Errorf("items must not be empty")
	}
	r := Report{Agent: "ara1552", Year: p.Year, Areas: len(p.Items),
		Disclaimer: "Educational explorer over supplied data; not legal advice. Confirm in official budget records."}
	for _, it := range p.Items {
		if it.Planned < 0 || it.Executed < 0 {
			return Report{}, fmt.Errorf("amounts must be >= 0 (%s)", it.Area)
		}
		pct := 0.0
		if it.Planned > 0 {
			pct = math.Round(1000*it.Executed/it.Planned) / 10
		}
		flag := "on_track"
		if pct > 100 {
			flag = "over_executed"
		} else if pct < 60 {
			flag = "under_executed"
		}
		if flag != "on_track" {
			r.FlaggedAreas++
		}
		r.TotalPlanned += it.Planned
		r.TotalExecuted += it.Executed
		r.ByArea = append(r.ByArea, AreaResult{it.Area, it.Planned, it.Executed, pct, flag})
	}
	if r.TotalPlanned > 0 {
		r.ExecutionPct = math.Round(1000*r.TotalExecuted/r.TotalPlanned) / 10
	}
	sorted := append([]AreaResult(nil), r.ByArea...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].ExecutionPct < sorted[j].ExecutionPct })
	r.LowestArea = sorted[0].Area
	r.HighestArea = sorted[len(sorted)-1].Area
	return r, nil
}
