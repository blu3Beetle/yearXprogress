// Package progress computes year-progress and renders it as a bar + post body.
package progress

import (
	"strconv"
	"strings"
	"time"
)

const (
	barSize      = 20
	darkBarChar  = "▓"
	lightBarChar = "░"
)

// Snapshot is a single point-in-time reading of year progress.
type Snapshot struct {
	Year       int
	Percentage int // floor'd whole-number percentage, 0-100
	Bar        string
	Text       string
}

func Compute(now time.Time) Snapshot {
	year := now.Year()
	daysInYear := time.Date(year, time.December, 31, 0, 0, 0, 0, now.Location()).YearDay()

	pct := float64(now.YearDay()) / float64(daysInYear) * 100
	whole := int(pct)

	bar := Bar(pct)
	text := "YearProgress - " + bar + " " + strconv.Itoa(whole) + "%"

	return Snapshot{
		Year:       year,
		Percentage: whole,
		Bar:        bar,
		Text:       text,
	}
}

// Bar renders a percentage as a row of barSize shade characters.
func Bar(percentage float64) string {
	completed := int(float64(barSize) * (percentage / 100))
	if completed > barSize {
		completed = barSize
	}

	var b strings.Builder
	for i := 0; i < barSize; i++ {
		if i < completed {
			b.WriteString(darkBarChar)
		} else {
			b.WriteString(lightBarChar)
		}
	}
	return b.String()
}
