package signal

import (
	"math"
	"testing"
)

func TestWindow_Hann(t *testing.T) {
	data := []float64{1, 1, 1, 1, 1, 1, 1, 1}
	out := Window(data, Hann)
	if math.Abs(out[0]) > 0.001 {
		t.Errorf("Hann[0] should be ~0, got %f", out[0])
	}
	mid := len(out) / 2
	if out[mid] < 0.8 {
		t.Errorf("Hann[mid] should be near 1, got %f", out[mid])
	}
}

func TestWindow_Hamming(t *testing.T) {
	data := []float64{1, 1, 1, 1, 1}
	out := Window(data, Hamming)
	if out[0] < 0.05 || out[0] > 0.12 {
		t.Errorf("Hamming[0] expected ~0.08, got %f", out[0])
	}
}

func TestWindow_Blackman(t *testing.T) {
	data := make([]float64, 64)
	for i := range data {
		data[i] = 1.0
	}
	out := Window(data, Blackman)
	if math.Abs(out[0]) > 0.01 {
		t.Errorf("Blackman[0] should be ~0, got %f", out[0])
	}
}

func TestWindow_Rectangular(t *testing.T) {
	data := []float64{3, 5, 7}
	out := Window(data, Rectangular)
	for i, v := range out {
		if v != data[i] {
			t.Errorf("Rectangular should not alter data: out[%d]=%f", i, v)
		}
	}
}

func TestWindow_Triangular(t *testing.T) {
	data := []float64{1, 1, 1, 1, 1}
	out := Window(data, Triangular)
	if math.Abs(out[2]-1.0) > 0.001 {
		t.Errorf("Triangular center should be 1, got %f", out[2])
	}
	if math.Abs(out[0]) > 0.001 {
		t.Errorf("Triangular[0] should be 0, got %f", out[0])
	}
}

func TestWindowEnergy(t *testing.T) {
	e := WindowEnergy(Rectangular, 100)
	if math.Abs(e-1.0) > 0.001 {
		t.Errorf("rectangular window energy should be 1, got %f", e)
	}
	eHann := WindowEnergy(Hann, 100)
	if eHann <= 0 || eHann >= 1 {
		t.Errorf("Hann energy should be in (0,1), got %f", eHann)
	}
}

func TestWindowCoherentGain(t *testing.T) {
	g := WindowCoherentGain(Rectangular, 100)
	if math.Abs(g-1.0) > 0.001 {
		t.Errorf("rectangular coherent gain should be 1, got %f", g)
	}
}

func TestWindow_Empty(t *testing.T) {
	if Window(nil, Hann) != nil {
		t.Error("empty data should return nil")
	}
}
