package main

import (
	"fmt"
	"sort"
)

type Stage struct {
	Name       string  `json:"name"`
	Km         float64 `json:"km"`
	ElevationM float64 `json:"elevation_m"`
	Lodging    float64 `json:"lodging_cost"`
	Water      bool    `json:"water"`
}

type Input struct {
	PaceKmDay float64 `json:"pace_km_day"`
	Budget    float64 `json:"budget"`
	Stages    []Stage `json:"stages"`
}

type Item struct {
	Name   string  `json:"name"`
	Sub    string  `json:"sub"`
	Cost   float64 `json:"cost"`
	Metric float64 `json:"metric"`
	Badge  string  `json:"badge"`
	Day    int     `json:"day"`
	Score  float64 `json:"difficulty"`
	Water  bool    `json:"water"`
}

type Result struct {
	Items        []Item   `json:"items"`
	Days         int      `json:"days"`
	TotalKm      float64  `json:"total_km"`
	TotalElev    float64  `json:"total_elevation_m"`
	LodgingTotal float64  `json:"lodging_total"`
	Hardest      string   `json:"hardest_stage"`
	NoWater      []string `json:"stages_without_water"`
	WithinBudget bool     `json:"within_budget"`
	DayKm        []float64 `json:"day_km"`
}

func demoInput() Input {
	return Input{PaceKmDay: 24, Budget: 400, Stages: []Stage{
		{"Old Mill Bridge", 18, 240, 55, true},
		{"Stone Chapel", 22, 410, 60, true},
		{"Pine Ridge Pass", 26, 780, 48, false},
		{"River Ford Village", 15, 180, 52, true},
		{"Abbey of the Bells", 20, 350, 65, true},
		{"Summit Sanctuary", 12, 620, 0, true},
	}}
}

// Difficulty scores kilometres plus climb (100 m of gain ~ 1 km).
func difficulty(s Stage) float64 { return s.Km + s.ElevationM/100 }

func planRoute(in Input) (Result, error) {
	if len(in.Stages) == 0 {
		return Result{}, fmt.Errorf("no stages")
	}
	if in.PaceKmDay <= 0 {
		return Result{}, fmt.Errorf("pace_km_day must be > 0")
	}
	var r Result
	day, dayKm := 1, 0.0
	hardestScore := -1.0
	for i, s := range in.Stages {
		if s.Km <= 0 || s.ElevationM < 0 || s.Lodging < 0 {
			return Result{}, fmt.Errorf("invalid stage: %s", s.Name)
		}
		if dayKm > 0 && dayKm+s.Km > in.PaceKmDay {
			r.DayKm = append(r.DayKm, dayKm)
			// lodging at the end of the finished day = previous stage
			r.LodgingTotal += in.Stages[i-1].Lodging
			day++
			dayKm = 0
		}
		dayKm += s.Km
		r.TotalKm += s.Km
		r.TotalElev += s.ElevationM
		score := difficulty(s)
		if score > hardestScore {
			hardestScore, r.Hardest = score, s.Name
		}
		badge := fmt.Sprintf("day %d", day)
		if !s.Water {
			r.NoWater = append(r.NoWater, s.Name)
			badge += " · carry water"
		}
		r.Items = append(r.Items, Item{
			Name: s.Name, Cost: s.Lodging, Metric: s.Km, Badge: badge,
			Sub: fmt.Sprintf("day %d · %.0f m climb · difficulty %.1f", day, s.ElevationM, score),
			Day: day, Score: score, Water: s.Water,
		})
	}
	r.DayKm = append(r.DayKm, dayKm)
	r.Days = day
	if r.NoWater == nil {
		r.NoWater = []string{}
	}
	r.WithinBudget = in.Budget == 0 || r.LodgingTotal <= in.Budget
	return r, nil
}

func sortedByDifficulty(items []Item) []Item {
	out := append([]Item(nil), items...)
	sort.Slice(out, func(i, j int) bool { return out[i].Score > out[j].Score })
	return out
}

func show(r Result, lang string) string {
	titles := map[string]string{
		"en": "ARA 1892 — Pilgrimage and Heritage Routes (demo, 2026-12-18)",
		"pt": "ARA 1892 — Rotas de Peregrinação e Patrimônio (demo, 2026-12-18)",
		"es": "ARA 1892 — Rutas de Peregrinación y Patrimonio (demo, 2026-12-18)",
	}
	title, ok := titles[lang]
	if !ok {
		title = titles["en"]
	}
	out := title + "\n"
	for _, x := range r.Items {
		out += fmt.Sprintf("- day %d %-22s %5.1f km · difficulty %5.1f · lodging %6.2f\n", x.Day, x.Name, x.Metric, x.Score, x.Cost)
	}
	out += fmt.Sprintf("%d stages · %d walking days · %.1f km · %.0f m climb · lodging %.2f · hardest %s\n",
		len(r.Items), r.Days, r.TotalKm, r.TotalElev, r.LodgingTotal, r.Hardest)
	return out
}
