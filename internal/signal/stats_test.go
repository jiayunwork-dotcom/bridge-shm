package signal

import (
	"math"
	"testing"
)

func TestMean(t *testing.T) {
	s := Series{Data: []float64{1, 2, 3, 4, 5}}
	if math.Abs(Mean(s)-3.0) > 0.001 {
		t.Errorf("Mean expected 3.0, got %f", Mean(s))
	}
}

func TestVariance(t *testing.T) {
	s := Series{Data: []float64{2, 4, 4, 4, 5, 5, 7, 9}}
	v := Variance(s)
	if v < 3 || v > 5 {
		t.Errorf("Variance out of range: %f", v)
	}
}

func TestStdDev(t *testing.T) {
	s := Series{Data: []float64{2, 4, 4, 4, 5, 5, 7, 9}}
	sd := StdDev(s)
	if sd <= 0 {
		t.Error("StdDev should be > 0")
	}
}

func TestSkewness_Symmetric(t *testing.T) {
	s := Series{Data: []float64{-3, -2, -1, 0, 1, 2, 3}}
	sk := Skewness(s)
	if math.Abs(sk) > 0.01 {
		t.Errorf("symmetric skewness should be ~0, got %f", sk)
	}
}

func TestKurtosis_Normal(t *testing.T) {
	s := Series{Data: []float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}}
	k := Kurtosis(s)
	if k < 1 || k > 3.5 {
		t.Errorf("kurtosis out of range: %f", k)
	}
}

func TestCrestFactor(t *testing.T) {
	data := make([]float64, 1000)
	for i := range data {
		data[i] = math.Sin(2 * math.Pi * float64(i) / 100)
	}
	s := Series{Data: data}
	cf := CrestFactor(s)
	if math.Abs(cf-math.Sqrt(2)) > 0.05 {
		t.Errorf("sine crest factor expected ~1.414, got %f", cf)
	}
}

func TestZeroCrossings(t *testing.T) {
	s := Series{Data: []float64{1, -1, 1, -1, 1}}
	zc := ZeroCrossings(s)
	if zc != 4 {
		t.Errorf("expected 4 zero crossings, got %d", zc)
	}
}

func TestDuration(t *testing.T) {
	s := Series{SampleRate: 100, Data: make([]float64, 500)}
	d := Duration(s)
	if math.Abs(d-5.0) > 0.001 {
		t.Errorf("duration expected 5.0s, got %f", d)
	}
}

func TestEnergy(t *testing.T) {
	s := Series{Data: []float64{3, 4}} // 9 + 16 = 25
	if math.Abs(Energy(s)-25.0) > 0.001 {
		t.Errorf("energy expected 25, got %f", Energy(s))
	}
}

func TestPower(t *testing.T) {
	s := Series{Data: []float64{1, 1, 1, 1}}
	p := Power(s)
	if math.Abs(p-1.0) > 0.001 {
		t.Errorf("power expected 1.0, got %f", p)
	}
}
