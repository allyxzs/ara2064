package main

import (
	"fmt"
	"math"
)

// ARA 2064 core: education futures planning (pure, testable).
type Input struct {
	Students         float64 `json:"students"`
	Teachers         float64 `json:"teachers"`
	AIHours          float64 `json:"ai_hours"`
	BudgetPerStudent float64 `json:"budget_per_student"`
	DeviceAccessPct  float64 `json:"device_access_pct"`
	TrainingHours    float64 `json:"training_hours"`
}

type Metric struct {
	Key     string  `json:"key"`
	Value   float64 `json:"value"`
	Pct     float64 `json:"pct"`
	Display string  `json:"display"`
}
type Phase struct {
	Key     string  `json:"key"`
	Value   float64 `json:"value"`
	Display string  `json:"display"`
}
type Result struct {
	Agente   string   `json:"agente"`
	Score    float64  `json:"score"`
	Band     string   `json:"band"`
	Ratio    float64  `json:"students_per_teacher"`
	Coverage float64  `json:"tutor_coverage_pct"`
	Freed    float64  `json:"teacher_hours_freed_week"`
	Cost     float64  `json:"cost_per_student_year"`
	Gap      float64  `json:"equity_gap_pct"`
	Metrics  []Metric `json:"metrics"`
	Phases   []Phase  `json:"phases"`
	Flags    []string `json:"flags"`
}

func demoInput() Input {
	return Input{Students: 640, Teachers: 32, AIHours: 2.5, BudgetPerStudent: 420,
		DeviceAccessPct: 86, TrainingHours: 24}
}
func clamp100(v float64) float64 { return math.Max(0, math.Min(100, v)) }
func round1(v float64) float64   { return math.Round(v*10) / 10 }

func plan(in Input) (Result, error) {
	check := func(name string, v, lo, hi float64) error {
		if math.IsNaN(v) || v < lo || v > hi {
			return fmt.Errorf("%s must be between %v and %v", name, lo, hi)
		}
		return nil
	}
	for _, c := range []struct {
		n      string
		v, l, h float64
	}{
		{"students", in.Students, 10, 20000}, {"teachers", in.Teachers, 1, 2000},
		{"ai_hours", in.AIHours, 0, 10}, {"budget_per_student", in.BudgetPerStudent, 0, 20000},
		{"device_access_pct", in.DeviceAccessPct, 0, 100}, {"training_hours", in.TrainingHours, 0, 200},
	} {
		if err := check(c.n, c.v, c.l, c.h); err != nil {
			return Result{}, err
		}
	}
	ratio := in.Students / in.Teachers
	coverage := math.Min(1, in.AIHours/3) * in.DeviceAccessPct // % effectively covered
	freed := in.Teachers * math.Min(6, in.AIHours*1.4)         // marking/feedback hours/week
	cost := 55 + in.AIHours*36 + (100-in.DeviceAccessPct)*1.2  // licence + support + device gap
	gap := 100 - in.DeviceAccessPct
	budgetFit := 100.0
	if in.BudgetPerStudent > 0 {
		budgetFit = clamp100(100 - math.Max(0, cost-in.BudgetPerStudent)/in.BudgetPerStudent*100)
	} else if cost > 0 {
		budgetFit = 0
	}
	ratioScore := clamp100(100 - math.Max(0, ratio-18)*4)
	trainingScore := clamp100(in.TrainingHours / 36 * 100)
	score := round1(0.30*in.DeviceAccessPct + 0.25*coverage + 0.20*trainingScore +
		0.15*ratioScore + 0.10*budgetFit)
	band := "not_ready"
	if score >= 72 {
		band = "scale_ready"
	} else if score >= 50 {
		band = "pilot_ready"
	}
	flags := []string{}
	if gap > 20 {
		flags = append(flags, "access_gap")
	}
	if in.TrainingHours < 10 {
		flags = append(flags, "training_low")
	}
	if ratio > 30 {
		flags = append(flags, "ratio_high")
	}
	if cost > in.BudgetPerStudent {
		flags = append(flags, "over_budget")
	}
	if in.AIHours > 6 {
		flags = append(flags, "ai_overreliance")
	}
	metrics := []Metric{
		{"ratio", round1(ratio), ratioScore, fmt.Sprintf("%.1f", ratio)},
		{"coverage", round1(coverage), round1(coverage), fmt.Sprintf("%.0f%%", coverage)},
		{"freed", round1(freed), clamp100(freed), fmt.Sprintf("%.0f h", freed)},
		{"cost", round1(cost), budgetFit, fmt.Sprintf("%.0f", cost)},
		{"equity_gap", round1(gap), clamp100(100 - gap), fmt.Sprintf("%.0f%%", gap)},
		{"budget_fit", round1(budgetFit), round1(budgetFit), fmt.Sprintf("%.0f%%", budgetFit)},
	}
	phases := []Phase{
		{"pilot", 1, "1"}, {"scale", 3, "3"}, {"credentials", 5, "5"},
	}
	return Result{Agente: "ara2064", Score: score, Band: band, Ratio: round1(ratio),
		Coverage: round1(coverage), Freed: round1(freed), Cost: round1(cost), Gap: round1(gap),
		Metrics: metrics, Phases: phases, Flags: flags}, nil
}
