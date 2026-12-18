package main

import (
	"strings"
	"testing"
)

func TestDemoDeterministic(t *testing.T) {
	a, _ := plan(demoInput())
	b, _ := plan(demoInput())
	if a.Score != b.Score || a.Band != b.Band || a.Cost != b.Cost {
		t.Fatal("demo not deterministic")
	}
	if a.Ratio != 20 || a.Gap != 14 {
		t.Fatalf("ratio/gap = %v/%v", a.Ratio, a.Gap)
	}
}
func TestCoverageAndFreed(t *testing.T) {
	in := demoInput()
	in.AIHours = 0
	r, _ := plan(in)
	if r.Coverage != 0 || r.Freed != 0 {
		t.Fatal("zero AI hours must mean zero coverage/freed")
	}
	r2, _ := plan(demoInput())
	if r2.Coverage <= r.Coverage || r2.Score <= r.Score {
		t.Fatal("tutor hours should raise coverage and score")
	}
}
func TestFlags(t *testing.T) {
	in := Input{Students: 2000, Teachers: 40, AIHours: 8, BudgetPerStudent: 10,
		DeviceAccessPct: 50, TrainingHours: 2}
	r, _ := plan(in)
	for _, f := range []string{"access_gap", "training_low", "ratio_high", "over_budget", "ai_overreliance"} {
		found := false
		for _, x := range r.Flags {
			if x == f {
				found = true
			}
		}
		if !found {
			t.Fatalf("missing flag %s in %v", f, r.Flags)
		}
	}
}
func TestValidation(t *testing.T) {
	for _, in := range []Input{
		{Students: 1, Teachers: 1}, {Students: 100, Teachers: 0},
		{Students: 100, Teachers: 5, AIHours: 99},
		{Students: 100, Teachers: 5, DeviceAccessPct: 101},
	} {
		if _, err := plan(in); err == nil {
			t.Fatalf("expected error for %+v", in)
		}
	}
}
func TestGraficoDeterministic(t *testing.T) {
	if chartSVG() != chartSVG() || !strings.Contains(chartSVG(), "ARA 2064") {
		t.Fatal("chart not deterministic")
	}
}
