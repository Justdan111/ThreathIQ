// Package score rates how well supported a report is, from 5 to 95. It is a
// fixed set of rules, not a model, so every number can be explained. It measures
// supporting signals, not truth: only an admin marks a report verified.
package score

import "unicode/utf8"

type Signals struct {
	Description      string
	HasCoordinates   bool
	Photos           int
	Confirms         int
	Flags            int
	ReporterReviewed int // the reporter's earlier reports that were reviewed
	ReporterVerified int // ...and found accurate
}

const base = 25

func Confidence(s Signals) int {
	n := base
	switch length := utf8.RuneCountInString(s.Description); {
	case length >= 200:
		n += 10
	case length >= 80:
		n += 5
	}
	if s.HasCoordinates {
		n += 8
	}
	if s.Photos > 0 {
		n += 12
	}
	n += min(s.Confirms*6, 30)
	n -= min(s.Flags*10, 40)
	// One or two past reports say little about a reporter.
	if s.ReporterReviewed >= 3 {
		n += (2*s.ReporterVerified - s.ReporterReviewed) * 15 / s.ReporterReviewed
	}
	return max(5, min(95, n))
}
