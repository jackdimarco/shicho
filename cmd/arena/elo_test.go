package main

import (
	"math"
	"testing"
)

func TestFitBradleyTerryEloMonotonicAndExact(t *testing.T) {
	players := []string{"a", "b", "c"}
	// 75% win rate corresponds to ~191 Elo gap.
	outcomes := []pairOutcome{
		{a: "a", b: "b", aWins: 75, bWins: 25},
		{a: "b", b: "c", aWins: 75, bWins: 25},
		{a: "a", b: "c", aWins: 90, bWins: 10},
	}

	ratings := fitBradleyTerryElo(players, outcomes, "c", 0)
	if len(ratings) != 3 {
		t.Fatalf("len = %d, want 3", len(ratings))
	}
	if ratings[0].name != "a" || ratings[1].name != "b" || ratings[2].name != "c" {
		t.Fatalf("unexpected ordering: %+v", ratings)
	}
	if math.Abs(ratings[2].elo) > 1e-6 {
		t.Fatalf("anchor c elo = %f, want 0", ratings[2].elo)
	}
	if ratings[1].elo < 170 || ratings[1].elo > 210 {
		t.Fatalf("b elo = %.1f, expected ~191", ratings[1].elo)
	}
	if ratings[0].elo < 350 || ratings[0].elo > 410 {
		t.Fatalf("a elo = %.1f, expected ~382", ratings[0].elo)
	}
}

func TestFitBradleyTerryHandlesCleanSweepsWithoutInfinity(t *testing.T) {
	players := []string{"top", "mid", "low"}
	outcomes := []pairOutcome{
		{a: "top", b: "mid", aWins: 20, bWins: 0},
		{a: "mid", b: "low", aWins: 20, bWins: 0},
		{a: "top", b: "low", aWins: 20, bWins: 0},
	}

	ratings := fitBradleyTerryElo(players, outcomes, "low", 0)
	for _, r := range ratings {
		if math.IsNaN(r.elo) || math.IsInf(r.elo, 0) {
			t.Fatalf("non-finite elo for %s: %f", r.name, r.elo)
		}
	}
	if !(ratings[0].elo > ratings[1].elo && ratings[1].elo > ratings[2].elo) {
		t.Fatalf("expected strict ordering: %+v", ratings)
	}
}
