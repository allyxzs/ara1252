package main

import (
	"errors"
	"math"
)

// ARA 1252 Pricing Dashboard core: prices vs goals.
type Item struct {
	Name    string  `json:"name"`
	Current float64 `json:"current"`
	Target  float64 `json:"target"`
	Units   float64 `json:"units"`
}
type Input struct {
	Items []Item `json:"items"`
}
type Row struct {
	Name          string  `json:"name"`
	Current       float64 `json:"current"`
	Target        float64 `json:"target"`
	AttainmentPct float64 `json:"attainmentPct"`
	Revenue       float64 `json:"revenue"`
	TargetRevenue float64 `json:"targetRevenue"`
	Gap           float64 `json:"gap"`
	Status        string  `json:"status"`
}
type Summary struct {
	Revenue       float64 `json:"revenue"`
	TargetRevenue float64 `json:"targetRevenue"`
	AttainmentPct float64 `json:"attainmentPct"`
	OnTarget      int     `json:"onTarget"`
	BelowTarget   int     `json:"belowTarget"`
}
type Result struct {
	Summary Summary `json:"summary"`
	Items   []Row   `json:"items"`
}

var Demo = Input{Items: []Item{
	{Name: "Coffee 500g", Current: 24.9, Target: 27.9, Units: 410},
	{Name: "Olive oil", Current: 39.9, Target: 39.9, Units: 180},
	{Name: "Granola", Current: 16.5, Target: 19.9, Units: 260},
	{Name: "Honey 350g", Current: 31.9, Target: 29.9, Units: 95},
}}

func r2(v float64) float64 { return math.Round(v*100) / 100 }

func Panel(in Input) (Result, error) {
	if len(in.Items) == 0 {
		return Result{}, errors.New("items must be a non-empty list")
	}
	res := Result{Items: []Row{}}
	for _, it := range in.Items {
		if it.Name == "" || it.Current < 0 || it.Target <= 0 || it.Units < 0 {
			return Result{}, errors.New("each item needs name, current >= 0, target > 0, units >= 0")
		}
		att := it.Current / it.Target * 100
		status := "below"
		if att >= 100 {
			status = "on-target"
			res.Summary.OnTarget++
		} else {
			res.Summary.BelowTarget++
		}
		row := Row{Name: it.Name, Current: it.Current, Target: it.Target,
			AttainmentPct: r2(att), Revenue: r2(it.Current * it.Units),
			TargetRevenue: r2(it.Target * it.Units),
			Gap:           r2((it.Target - it.Current) * it.Units), Status: status}
		res.Items = append(res.Items, row)
		res.Summary.Revenue += row.Revenue
		res.Summary.TargetRevenue += row.TargetRevenue
	}
	res.Summary.Revenue = r2(res.Summary.Revenue)
	res.Summary.TargetRevenue = r2(res.Summary.TargetRevenue)
	if res.Summary.TargetRevenue > 0 {
		res.Summary.AttainmentPct = r2(res.Summary.Revenue / res.Summary.TargetRevenue * 100)
	}
	return res, nil
}
