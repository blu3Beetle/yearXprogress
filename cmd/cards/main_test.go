package main

import (
	"testing"
	"time"

	"github.com/blu3Beetle/yearXprogress/internal/progress"
)

// A card only knows the whole percentage; its bar must still match the one the
// bot posts on every day with that percentage.
func TestCardBarMatchesPostedBar(t *testing.T) {
	for _, year := range []int{2026, 2028} {
		for d := time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC); d.Year() == year; d = d.AddDate(0, 0, 1) {
			s := progress.Compute(d)
			if got := progress.Bar(float64(s.Percentage)); got != s.Bar {
				t.Errorf("%s (%d%%): card bar %s, posted bar %s", d.Format(time.DateOnly), s.Percentage, got, s.Bar)
			}
		}
	}
}

func TestEveryNumeralIsRectangular(t *testing.T) {
	for r, glyph := range digits {
		for row, line := range glyph {
			if len(line) != len(glyph[0]) {
				t.Errorf("%q row %d is %d wide, want %d", r, row, len(line), len(glyph[0]))
			}
		}
	}
}

func TestMoodsAreReadable(t *testing.T) {
	for i, m := range moods {
		if c := contrast(m.ground, m.fill); c < 4.5 {
			t.Errorf("mood %d: ground on fill is %.2f, want 4.5", i, c)
		}
		if c := contrast(m.pop, m.popInk()); c < 4.5 {
			t.Errorf("mood %d: pop ink on pop is %.2f, want 4.5", i, c)
		}
	}
}
