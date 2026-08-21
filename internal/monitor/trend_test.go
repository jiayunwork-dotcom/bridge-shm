package monitor

import (
	"math"
	"testing"
)

func TestLinearTrend_Increasing(t *testing.T) {
	samples := []Sample{
		{Time: 0, Freq: 10},
		{Time: 1, Freq: 12},
		{Time: 2, Freq: 14},
		{Time: 3, Freq: 16},
	}
	tr := LinearTrend(samples)
	if math.Abs(tr.Slope-2.0) > 0.001 {
		t.Errorf("slope expected 2.0, got %f", tr.Slope)
	}
	if tr.RSquared < 0.99 {
		t.Errorf("R^2 should be ~1 for perfect line, got %f", tr.RSquared)
	}
}

func TestLinearTrend_Decreasing(t *testing.T) {
	samples := []Sample{
		{Time: 0, Freq: 20},
		{Time: 1, Freq: 18},
		{Time: 2, Freq: 16},
	}
	tr := LinearTrend(samples)
	if !tr.IsDecreasing(0.5) {
		t.Error("expected decreasing trend")
	}
}

func TestLinearTrend_Predict(t *testing.T) {
	samples := []Sample{{Time: 0, Freq: 5}, {Time: 10, Freq: 15}}
	tr := LinearTrend(samples)
	pred := tr.Predict(5)
	if math.Abs(pred-10.0) > 0.01 {
		t.Errorf("predicted %f, expected 10.0", pred)
	}
}

func TestLinearTrend_TooFew(t *testing.T) {
	tr := LinearTrend([]Sample{{Time: 0, Freq: 5}})
	if tr.Slope != 0 {
		t.Error("single sample should give 0 slope")
	}
}

func TestMovingTrend(t *testing.T) {
	samples := []Sample{
		{Time: 0, Freq: 10},
		{Time: 1, Freq: 11},
		{Time: 2, Freq: 12},
		{Time: 3, Freq: 11},
		{Time: 4, Freq: 10},
	}
	trends := MovingTrend(samples, 3)
	if len(trends) != 3 {
		t.Fatalf("expected 3 windows, got %d", len(trends))
	}
	if trends[0].Slope <= 0 {
		t.Errorf("first window should have positive slope, got %f", trends[0].Slope)
	}
}

func TestRateOfChange(t *testing.T) {
	samples := []Sample{
		{Time: 0, Freq: 10},
		{Time: 1, Freq: 12},
		{Time: 2, Freq: 11},
	}
	rates := RateOfChange(samples)
	if len(rates) != 2 {
		t.Fatalf("expected 2 rates, got %d", len(rates))
	}
	if math.Abs(rates[0]-2.0) > 0.001 {
		t.Errorf("rate[0] expected 2.0, got %f", rates[0])
	}
	if math.Abs(rates[1]+1.0) > 0.001 {
		t.Errorf("rate[1] expected -1.0, got %f", rates[1])
	}
}

func TestCumulativeShift(t *testing.T) {
	samples := []Sample{
		{Time: 0, Freq: 10},
		{Time: 1, Freq: 9},
		{Time: 2, Freq: 8},
	}
	shifts := CumulativeShift(samples)
	if shifts[0] != 0 {
		t.Errorf("shift[0] should be 0, got %f", shifts[0])
	}
	if math.Abs(shifts[2]+2.0) > 0.001 {
		t.Errorf("shift[2] expected -2.0, got %f", shifts[2])
	}
}
