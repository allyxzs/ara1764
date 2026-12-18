package main

import (
	"math"
	"testing"
)

func TestDemoTotals(t *testing.T) {
	r, err := Analyze(DemoInput())
	if err != nil {
		t.Fatal(err)
	}
	if r.Total != 111 || r.MaxScore != 120 {
		t.Fatalf("total %d/%d, want 111/120", r.Total, r.MaxScore)
	}
	if math.Abs(r.Average-9.25) > 0.001 {
		t.Fatalf("average %.3f, want 9.25", r.Average)
	}
	if r.XCount != 2 || r.BestEnd != 56 {
		t.Fatalf("x=%d bestEnd=%d, want 2 and 56", r.XCount, r.BestEnd)
	}
}

func TestCentroidIsRightOfCentre(t *testing.T) {
	r, _ := Analyze(DemoInput())
	if r.CentroidDX <= 1.0 {
		t.Fatalf("centroid dx %.2f, want > 1", r.CentroidDX)
	}
	found := false
	for _, row := range r.Rows {
		if row.K == "sight" && row.V == "@sight_right" {
			found = true
		}
	}
	if !found {
		t.Fatal("expected sight_right row")
	}
}

func TestPerfectEnd(t *testing.T) {
	in := Input{DistanceM: 18, Ends: [][]Arrow{{{10, true, 0, 0}, {10, true, 0.5, 0}}}}
	r, err := Analyze(in)
	if err != nil {
		t.Fatal(err)
	}
	if r.Total != 20 || r.Consistency != 100 {
		t.Fatalf("total %d consistency %d", r.Total, r.Consistency)
	}
}

func TestParseFlatArrows(t *testing.T) {
	in, err := ParseInput([]byte(`{"distanceM":30,"arrows":[{"score":9,"dx":1,"dy":2}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(in.Ends) != 1 || len(in.Ends[0]) != 1 {
		t.Fatal("flat arrows not wrapped into an end")
	}
}

func TestInvalidInputs(t *testing.T) {
	cases := []Input{
		{DistanceM: 1, Ends: [][]Arrow{{{9, false, 0, 0}}}},
		{DistanceM: 70},
		{DistanceM: 70, Ends: [][]Arrow{{{11, false, 0, 0}}}},
		{DistanceM: 70, Ends: [][]Arrow{{{9, false, 500, 0}}}},
	}
	for i, in := range cases {
		if err := Validate(in); err == nil {
			t.Fatalf("case %d should fail", i)
		}
	}
	if _, err := ParseInput([]byte("{bad")); err == nil {
		t.Fatal("bad JSON should fail")
	}
}

func TestChartDeterministic(t *testing.T) {
	if GraficoSVG() != GraficoSVG() {
		t.Fatal("chart not deterministic")
	}
}
