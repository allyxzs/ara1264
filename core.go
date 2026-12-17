package main

import (
	"encoding/json"
	"fmt"
	"math"
)

type Input struct {
	Monthly       float64 `json:"monthly"`
	Months        int     `json:"months"`
	EscalationPct float64 `json:"escalationPct"`
	DiscountPct   float64 `json:"discountPct"`
	LateFeePct    float64 `json:"lateFeePct"`
}
type Item struct {
	Name   string  `json:"name"`
	Score  float64 `json:"score"`
	Status string  `json:"status"`
	Detail string  `json:"detail"`
	Total  float64 `json:"total"`
}
type Result struct {
	Items   []Item            `json:"items"`
	Stats   []string          `json:"stats"`
	Summary map[string]any    `json:"summary"`
	Input   Input             `json:"input"`
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }
func totalFor(in Input, escMul, discMul float64, late bool) float64 {
	total := 0.0
	for m := 0; m < in.Months; m++ {
		year := float64(m / 12)
		v := in.Monthly * (1 - in.DiscountPct*discMul/100) * math.Pow(1+in.EscalationPct*escMul/100, year)
		if late {
			v *= 1 + in.LateFeePct/100
		}
		total += v
	}
	return round2(total)
}
func Simulate(in Input) (Result, error) {
	if in.Monthly <= 0 || in.Monthly > 1e9 {
		return Result{}, fmt.Errorf("monthly must be > 0")
	}
	if in.Months < 1 || in.Months > 360 {
		return Result{}, fmt.Errorf("months must be 1..360")
	}
	if in.EscalationPct < 0 || in.EscalationPct > 100 || in.DiscountPct < 0 || in.DiscountPct > 90 || in.LateFeePct < 0 || in.LateFeePct > 100 {
		return Result{}, fmt.Errorf("percentages out of range")
	}
	base := totalFor(in, 1, 1, false)
	opt := totalFor(in, 0.5, 1.5, false)
	cons := totalFor(in, 1.6, 0.5, true)
	mk := func(name string, total float64, note string) Item {
		score := 0.0
		if cons > 0 {
			score = round2(total / cons * 100)
		}
		status := "ok"
		if name == "Conservative" {
			status = "attention"
		}
		return Item{Name: name, Score: score, Status: status, Total: total,
			Detail: fmt.Sprintf("total %.2f · effective %.2f/month · %s", total, round2(total/float64(in.Months)), note)}
	}
	items := []Item{
		mk("Optimistic", opt, "half escalation, 1.5x discount, no late fees"),
		mk("Base", base, "escalation and discount as entered"),
		mk("Conservative", cons, "1.6x escalation, half discount, late fee every month"),
	}
	stats := []string{fmt.Sprintf("%.0f", base), fmt.Sprintf("%.0f", base/float64(in.Months)), fmt.Sprintf("%.0f", opt), fmt.Sprintf("%.0f", cons)}
	return Result{Items: items, Stats: stats, Input: in, Summary: map[string]any{
		"baseTotal": base, "optimisticTotal": opt, "conservativeTotal": cons,
		"effectiveMonthly": round2(base / float64(in.Months)), "spread": round2(cons - opt)}}, nil
}
func DemoInput() Input {
	return Input{Monthly: 8000, Months: 24, EscalationPct: 5, DiscountPct: 10, LateFeePct: 2}
}
func Demo() Result { r, _ := Simulate(DemoInput()); return r }
func ParseInput(data []byte) (Result, error) {
	var wrap struct {
		Scenario *Input `json:"scenario"`
	}
	var in Input
	if err := json.Unmarshal(data, &wrap); err == nil && wrap.Scenario != nil {
		in = *wrap.Scenario
	} else if err := json.Unmarshal(data, &in); err != nil {
		return Result{}, err
	}
	return Simulate(in)
}
func GraficoSVG() string {
	r := Demo()
	s := fmt.Sprintf("<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 860 %d\"><rect width=\"100%%\" height=\"100%%\" fill=\"#1c120a\"/><text x=\"30\" y=\"40\" fill=\"#e8a06a\" font-size=\"24\" font-weight=\"bold\">ARA 1264 · Contract scenario totals</text>\n", 90+len(r.Items)*44)
	for i, it := range r.Items {
		y := 70 + i*44
		w := it.Score * 5.2
		s += fmt.Sprintf("<text x=\"30\" y=\"%d\" fill=\"#f4f1ea\" font-size=\"16\">%s</text><rect x=\"190\" y=\"%d\" width=\"%.1f\" height=\"24\" rx=\"8\" fill=\"#e8a06a\"/><text x=\"%.1f\" y=\"%d\" fill=\"#e8a06a\" font-size=\"16\">%.0f</text>\n", y+18, it.Name, y, w, 200+w, y+18, it.Total)
	}
	return s + "</svg>\n"
}
