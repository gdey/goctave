package plot

import (
	"errors"
	"testing"
)

func TestStateLimits(t *testing.T) {
	s := NewState()
	s.SetLimits(Limits{MaxFigures: 2, MaxPoints: 100})
	if err := s.CheckNewFigure(0); err != nil {
		t.Fatal(err)
	}
	s.Figure(1)
	s.Figure(5)
	if err := s.CheckNewFigure(5); err != nil {
		t.Errorf("existing figure: %v", err)
	}
	err := s.CheckNewFigure(0)
	var le *LimitError
	if !errors.As(err, &le) || le.What != "figures" || le.Limit != 2 || !errors.Is(err, ErrLimit) {
		t.Fatalf("third figure: err = %v", err)
	}
	if got := err.Error(); got != "too many open figures (limit 2)" {
		t.Errorf("message = %q", got)
	}
	ax := s.Gca()
	x := make([]float64, 60)
	if err := s.Add(ax, NewLine(x, x)); err != nil {
		t.Fatal(err)
	}
	before := len(ax.Objects)
	err = s.Add(ax, NewLine(x, x))
	if !errors.As(err, &le) || le.What != "points" {
		t.Fatalf("second line: err = %v", err)
	}
	if got := err.Error(); got != "too many points for this figure (limit 100)" {
		t.Errorf("message = %q", got)
	}
	if len(ax.Objects) != before {
		t.Error("a rejected Add changed the axes")
	}
	// The limit is per figure, summed over its axes.
	ax2 := s.Gcf().AddAxes(NewAxes())
	if err := s.Add(ax2, NewLine(x, x)); err == nil {
		t.Error("points of other axes of the figure were not counted")
	}
	if err := s.Add(s.Figure(1).Gca(), NewLine(x, x)); err != nil {
		t.Errorf("another figure has its own allowance: %v", err)
	}
	// Removing objects frees the allowance; replaced data is recounted.
	ax.Objects = nil
	if err := s.Add(ax, NewLine(x, x)); err != nil {
		t.Errorf("after clearing: %v", err)
	}
	ax.Objects[0].(*Line).X = make([]float64, 500)
	ax.InvalidatePoints()
	if err := s.CheckPoints(s.Owner(ax)); err == nil {
		t.Error("CheckPoints missed data replaced in place")
	}
	s.Figure(5)
	if err := s.CheckData(1); err == nil {
		t.Error("CheckData on a full figure")
	}
	if p := Points(NewStairs(x, x)); p != 120 {
		t.Errorf("Points(stairs) = %d", p)
	}
	if p := Points(NewText(0, 0, "")); p != 1 {
		t.Errorf("Points(text) = %d", p)
	}
}
