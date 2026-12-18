// core.go — ARA 1764 Archery Score Lab core (pure, testable, stdlib only).
package main

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
)

// Arrow is one logged arrow: score 0-10 (X counts 10, flagged), and the
// impact offset from centre in centimetres (dx right, dy up).
type Arrow struct {
	Score int     `json:"score"`
	X     bool    `json:"x,omitempty"`
	DX    float64 `json:"dx"`
	DY    float64 `json:"dy"`
}

type Input struct {
	DistanceM float64   `json:"distanceM"`
	Ends      [][]Arrow `json:"ends"`
	Arrows    []Arrow   `json:"arrows,omitempty"`
}

type Metric struct {
	K string `json:"k"`
	V string `json:"v"`
}

type Result struct {
	Input   Input    `json:"input"`
	Metrics []Metric `json:"metrics"`
	Rows    []Metric `json:"rows"`
	Table   struct {
		Headers []string   `json:"headers"`
		Rows    [][]string `json:"rows"`
	} `json:"table"`
	Notes []string `json:"notes"`
	Hero  struct {
		Labels []string `json:"labels"`
		Values []int    `json:"values"`
	} `json:"hero"`
	Total       int     `json:"total"`
	MaxScore    int     `json:"maxScore"`
	Average     float64 `json:"average"`
	XCount      int     `json:"xCount"`
	GroupRadius float64 `json:"groupRadiusCm"`
	CentroidDX  float64 `json:"centroidDxCm"`
	CentroidDY  float64 `json:"centroidDyCm"`
	BestEnd     int     `json:"bestEnd"`
	Consistency int     `json:"consistency"`
}

func DemoInput() Input {
	return Input{DistanceM: 70, Ends: [][]Arrow{
		{{10, true, 1.2, 0.8}, {10, false, -2.0, 1.5}, {9, false, 3.4, -1.0},
			{9, false, 2.2, 2.8}, {8, false, 5.1, -3.2}, {10, true, 0.4, -0.6}},
		{{9, false, 2.8, 1.1}, {10, false, 1.0, -1.4}, {9, false, 4.0, 0.2},
			{8, false, 6.0, -2.5}, {10, false, -1.2, 0.9}, {9, false, 3.1, 3.0}},
	}}
}

func ParseInput(data []byte) (Input, error) {
	var in Input
	if err := json.Unmarshal(data, &in); err != nil {
		return in, fmt.Errorf("invalid JSON: %w", err)
	}
	if len(in.Ends) == 0 && len(in.Arrows) > 0 {
		in.Ends = [][]Arrow{in.Arrows}
	}
	if in.DistanceM == 0 {
		in.DistanceM = 70
	}
	return in, Validate(in)
}

func Validate(in Input) error {
	if in.DistanceM < 5 || in.DistanceM > 120 {
		return fmt.Errorf("distanceM must be between 5 and 120")
	}
	if len(in.Ends) == 0 || len(in.Ends) > 24 {
		return fmt.Errorf("ends must have 1 to 24 ends")
	}
	for i, end := range in.Ends {
		if len(end) == 0 || len(end) > 12 {
			return fmt.Errorf("end %d must have 1 to 12 arrows", i+1)
		}
		for _, a := range end {
			if a.Score < 0 || a.Score > 10 {
				return fmt.Errorf("arrow score must be between 0 and 10")
			}
			if math.Abs(a.DX) > 100 || math.Abs(a.DY) > 100 {
				return fmt.Errorf("arrow offset must be within 100 cm of centre")
			}
		}
	}
	return nil
}

func Analyze(in Input) (Result, error) {
	if err := Validate(in); err != nil {
		return Result{}, err
	}
	var r Result
	r.Input = in
	r.Notes = []string{"note_wind", "note_range"}
	var all []Arrow
	endTotals := []int{}
	for _, end := range in.Ends {
		sub := 0
		for _, a := range end {
			sub += a.Score
			all = append(all, a)
			if a.X {
				r.XCount++
			}
		}
		endTotals = append(endTotals, sub)
		if sub > r.BestEnd {
			r.BestEnd = sub
		}
		r.Table.Rows = append(r.Table.Rows, []string{
			fmt.Sprint(len(r.Table.Rows) + 1), fmt.Sprint(len(end)),
			fmt.Sprint(sub), fmt.Sprintf("%.2f", float64(sub)/float64(len(end)))})
	}
	r.Table.Headers = []string{"end", "arrows", "subtotal", "avg"}
	for _, a := range all {
		r.Total += a.Score
		r.CentroidDX += a.DX
		r.CentroidDY += a.DY
	}
	n := float64(len(all))
	r.MaxScore = len(all) * 10
	r.Average = float64(r.Total) / n
	r.CentroidDX /= n
	r.CentroidDY /= n
	// Group radius: mean distance from the centroid; consistency from spread.
	var distSum, varSum float64
	scores := []float64{}
	for _, a := range all {
		distSum += math.Hypot(a.DX-r.CentroidDX, a.DY-r.CentroidDY)
		varSum += (float64(a.Score) - r.Average) * (float64(a.Score) - r.Average)
		scores = append(scores, float64(a.Score))
	}
	r.GroupRadius = distSum / n
	sd := math.Sqrt(varSum / n)
	r.Consistency = int(math.Max(0, math.Min(100, math.Round(100-sd*24))))
	sort.Float64s(scores)
	// Follow the group: arrows right of centre -> move the sight right
	// (estimate from logged arrows; confirm with a sighting end).
	sight := "sight_centered"
	if r.CentroidDX > 1.0 {
		sight = "sight_right"
	} else if r.CentroidDX < -1.0 {
		sight = "sight_left"
	}
	recommendation := "rec_tight"
	centreDist := math.Hypot(r.CentroidDX, r.CentroidDY)
	if r.GroupRadius > 6 {
		recommendation = "rec_form"
	} else if centreDist > 2.5 {
		recommendation = "rec_shift"
	}
	r.Metrics = []Metric{
		{"total", fmt.Sprintf("%d/%d", r.Total, r.MaxScore)},
		{"avg", fmt.Sprintf("%.2f", r.Average)},
		{"x", fmt.Sprint(r.XCount)},
		{"group", fmt.Sprintf("%.1f cm", r.GroupRadius)},
	}
	r.Rows = []Metric{
		{"centroid", fmt.Sprintf("%+.1f, %+.1f", r.CentroidDX, r.CentroidDY)},
		{"sight", "@" + sight},
		{"bestEnd", fmt.Sprint(r.BestEnd)},
		{"consistency", fmt.Sprint(r.Consistency)},
		{"recommendation", "@" + recommendation},
	}
	for i, a := range all {
		r.Hero.Labels = append(r.Hero.Labels, fmt.Sprintf("A%d", i+1))
		r.Hero.Values = append(r.Hero.Values, a.Score)
	}
	_ = endTotals
	return r, nil
}

func DemoReport() string {
	r, _ := Analyze(DemoInput())
	s := "ARA 1764 — Archery Score Lab (demo, 2026-12-18)\n70 m, 2 ends of 6 arrows\n"
	for i, row := range r.Table.Rows {
		s += fmt.Sprintf("end %d: %s points (avg %s)\n", i+1, row[2], row[3])
	}
	s += fmt.Sprintf("total %d/%d | average %.2f | X count %d | group radius %.1f cm\n",
		r.Total, r.MaxScore, r.Average, r.XCount, r.GroupRadius)
	s += fmt.Sprintf("group centre dx %+.1f cm, dy %+.1f cm | consistency %d/100\n",
		r.CentroidDX, r.CentroidDY, r.Consistency)
	s += "Shoot only at a proper range; sight moves are estimates from logged arrows.\n"
	return s
}
