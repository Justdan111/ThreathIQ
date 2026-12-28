package score

import (
	"strings"
	"testing"
)

func TestConfidence(t *testing.T) {
	cases := []struct {
		name string
		in   Signals
		want int
	}{
		{"bare report", Signals{Description: "short"}, 25},
		{"detailed, located, photographed", Signals{Description: strings.Repeat("é", 200), HasCoordinates: true, Photos: 3}, 55},
		{"confirmations are capped", Signals{Confirms: 500}, 55},
		{"flags lower it to the floor", Signals{Flags: 9}, 5},
		{"never certain", Signals{Description: strings.Repeat("a", 300), HasCoordinates: true, Photos: 1, Confirms: 99, ReporterReviewed: 9, ReporterVerified: 9}, 95},
		{"short track record is ignored", Signals{ReporterReviewed: 2, ReporterVerified: 2}, 25},
		{"poor track record lowers it", Signals{ReporterReviewed: 4}, 10},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := Confidence(c.in); got != c.want {
				t.Errorf("got %d, want %d", got, c.want)
			}
		})
	}
}
