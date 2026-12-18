package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestPlanRoute(t *testing.T) {
	r, err := planRoute(demoInput())
	if err != nil {
		t.Fatal(err)
	}
	if r.TotalKm != 113 || r.TotalElev != 2580 {
		t.Fatalf("totals km=%v elev=%v", r.TotalKm, r.TotalElev)
	}
	// pace 24: [18][22][26][15][20][12] -> 6 days, lodging at day ends except last
	if r.Days != 6 {
		t.Fatalf("days=%d dayKm=%v", r.Days, r.DayKm)
	}
	if r.LodgingTotal != 55+60+48+52+65 {
		t.Fatalf("lodging=%v", r.LodgingTotal)
	}
	if r.Hardest != "Pine Ridge Pass" {
		t.Fatalf("hardest=%s", r.Hardest)
	}
	if len(r.NoWater) != 1 || r.NoWater[0] != "Pine Ridge Pass" {
		t.Fatalf("noWater=%v", r.NoWater)
	}
	if !r.WithinBudget {
		t.Fatal("should be within budget 400")
	}
}

func TestFasterPaceFewerDays(t *testing.T) {
	in := demoInput()
	in.PaceKmDay = 45
	r, err := planRoute(in)
	if err != nil {
		t.Fatal(err)
	}
	if r.Days >= 6 {
		t.Fatalf("days=%d", r.Days)
	}
	for _, km := range r.DayKm {
		if km > 45 {
			t.Fatalf("day over pace: %v", r.DayKm)
		}
	}
}

func TestInvalid(t *testing.T) {
	if _, err := planRoute(Input{PaceKmDay: 24}); err == nil {
		t.Fatal("expected error for no stages")
	}
	if _, err := planRoute(Input{Stages: demoInput().Stages}); err == nil {
		t.Fatal("expected error for pace 0")
	}
}

func TestChartDeterministic(t *testing.T) {
	r, _ := planRoute(demoInput())
	if chartSVG(r) != chartSVG(r) || !strings.Contains(chartSVG(r), "Pine Ridge Pass") {
		t.Fatal("chart not deterministic")
	}
}

func TestHealthAndDemo(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"porta":18920`) {
		t.Fatalf("health %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || body["days"] == nil {
		t.Fatalf("demo %v %s", err, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/route", strings.NewReader(`{"pace_km_day":24,"stages":[]}`)))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestI18nParityAndReadmes(t *testing.T) {
	re := regexp.MustCompile(`"(en|pt|es)": \{([^}]*)\}`)
	blocks := re.FindAllStringSubmatch(pageHTML, -1)
	if len(blocks) != 3 {
		t.Fatalf("i18n blocks=%d", len(blocks))
	}
	keyRe := regexp.MustCompile(`"(\w+)":`)
	sets := make([]map[string]bool, 3)
	for i, b := range blocks {
		sets[i] = map[string]bool{}
		for _, k := range keyRe.FindAllStringSubmatch(b[2], -1) {
			sets[i][k[1]] = true
		}
	}
	for k := range sets[0] {
		if !sets[1][k] || !sets[2][k] {
			t.Fatalf("key %s missing in pt/es", k)
		}
	}
	if !strings.Contains(pageHTML, "localStorage") || !strings.Contains(pageHTML, `data-lang="pt"`) {
		t.Fatal("selector/localStorage missing")
	}
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, other := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
			if !strings.Contains(string(raw), other) {
				t.Fatalf("%s does not link %s", f, other)
			}
		}
	}
}
