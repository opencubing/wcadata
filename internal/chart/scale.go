package chart

import (
	"fmt"
	"math"

	"github.com/bryanlundberg/wcadata/internal/locale"
)

type Scale struct {
	Name    string
	Minutes bool
	Value   func(float64) float64 // takes a result as the export stores it
	Text    func(float64) string  // takes what value returns, like the others
	Axis    func(float64) string
	Step    func(float64) float64
}

func (s Scale) Suffix() string {
	if s.Minutes {
		return ""
	}
	return " " + s.Name
}

var PercentScale = Scale{
	Name:  "percent",
	Value: func(v float64) float64 { return v },
	Text:  func(v float64) string { return fmt.Sprintf("%.1f%%", v) },
	Axis:  func(v float64) string { return locale.FormatCount(int(v)) + "%" },
	Step:  func(highest float64) float64 { return max(1, AxisStep(highest)) },
}

func AxisTop(highest, step float64) float64 { return max(1, math.Ceil(highest/step)) * step }

func AxisStep(highest float64) float64 {
	if highest <= 0 {
		return 1
	}
	unit := math.Pow(10, math.Floor(math.Log10(highest/5)))
	for _, m := range []float64{1, 2, 5} {
		if highest/(m*unit) <= 5 {
			return m * unit
		}
	}
	return 10 * unit
}

func ClockStep(highest float64) float64 {
	for _, step := range []float64{15, 30, 60, 120, 300, 600, 1200} {
		if highest <= 5*step {
			return step
		}
	}
	return 3600
}

func Clock(seconds float64) string {
	s := int(math.Round(seconds))
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}

func LocalScale(l locale.Locale, s Scale) Scale {
	text, axis := s.Text, s.Axis
	s.Text = func(v float64) string { return l.Decimal(text(v)) }
	s.Axis = func(v float64) string { return l.Decimal(axis(v)) }
	return s
}

func LocalPercentScale(l locale.Locale) Scale {
	s := PercentScale
	s.Text = func(v float64) string { return l.PercentText(PercentScale.Text(v)) }
	s.Axis = func(v float64) string { return l.PercentText(PercentScale.Axis(v)) }
	return s
}

func TimeText(seconds float64) string {
	if text := fmt.Sprintf("%.2f", math.Round(seconds*100)/100); seconds < 60 && text != "60.00" {
		return text
	}
	return Clock(seconds)
}
