package signal

import (
	"math"
	"testing"
)

func TestAutoCorrelation_Peak(t *testing.T) {
	data := []float64{1, 2, 3, 4, 3, 2, 1}
	ac := AutoCorrelation(data)
	center := len(ac) / 2
	for i, v := range ac {
		if v > ac[center]+0.001 {
			t.Errorf("autocorrelation at lag %d (%f) exceeds zero-lag (%f)", i-center, v, ac[center])
		}
	}
}

func TestCrossCorrelation_Shift(t *testing.T) {
	a := []float64{0, 0, 1, 2, 3, 2, 1, 0, 0, 0}
	b := []float64{0, 0, 0, 0, 1, 2, 3, 2, 1, 0}
	xc := CrossCorrelation(a, b)
	lag := PeakLag(xc)
	if lag != 2 {
		t.Errorf("expected peak lag=2, got %d", lag)
	}
}

func TestPeakCorrelation(t *testing.T) {
	data := []float64{1, 0, 0, 0, 1}
	ac := AutoCorrelation(data)
	peak := PeakCorrelation(ac)
	if peak < 0.99 {
		t.Errorf("auto-correlation peak should be ~1, got %f", peak)
	}
}

func TestCovariance_Positive(t *testing.T) {
	a := []float64{1, 2, 3, 4, 5}
	b := []float64{2, 4, 6, 8, 10}
	cov := Covariance(a, b)
	if cov <= 0 {
		t.Errorf("positive covariance expected, got %f", cov)
	}
}

func TestCovariance_Zero(t *testing.T) {
	a := []float64{1, 1, 1}
	b := []float64{2, 3, 4}
	cov := Covariance(a, b)
	if math.Abs(cov) > 0.001 {
		t.Errorf("covariance with constant should be 0, got %f", cov)
	}
}

func TestPearsonCorrelation(t *testing.T) {
	a := []float64{1, 2, 3, 4, 5}
	b := []float64{2, 4, 6, 8, 10} // 完全线性相关
	r := PearsonCorrelation(a, b)
	if math.Abs(r-1.0) > 0.001 {
		t.Errorf("expected Pearson r=1, got %f", r)
	}
}

func TestPearsonCorrelation_Negative(t *testing.T) {
	a := []float64{1, 2, 3, 4, 5}
	b := []float64{10, 8, 6, 4, 2} // 完全负相关
	r := PearsonCorrelation(a, b)
	if math.Abs(r+1.0) > 0.001 {
		t.Errorf("expected Pearson r=-1, got %f", r)
	}
}

func TestCrossCorrelation_Empty(t *testing.T) {
	if CrossCorrelation(nil, []float64{1}) != nil {
		t.Error("nil input should return nil")
	}
}
