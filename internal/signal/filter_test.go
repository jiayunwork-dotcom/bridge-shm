package signal

import (
	"math"
	"testing"
)

func TestLowPass_Smooth(t *testing.T) {
	data := make([]float64, 32)
	for i := 16; i < 32; i++ {
		data[i] = 1.0
	}
	out := LowPass(data, 0.3)
	if out == nil {
		t.Fatal("nil output")
	}
	if out[31] < 0.9 {
		t.Errorf("expected convergence to ~1, got %f", out[31])
	}
	if out[10] > 0.001 {
		t.Errorf("expected ~0 before step, got %f", out[10])
	}
}

func TestHighPass_RemoveDC(t *testing.T) {
	data := make([]float64, 256)
	for i := range data {
		data[i] = 5.0 + math.Sin(2*math.Pi*float64(i)/16)
	}
	out := HighPass(data, 0.95)
	sum := 0.0
	for _, v := range out {
		sum += v
	}
	avg := math.Abs(sum / float64(len(out)))
	if avg > 2.0 {
		t.Errorf("high pass should reduce DC significantly, avg=%f", avg)
	}
}

func TestBandPass(t *testing.T) {
	data := make([]float64, 128)
	for i := range data {
		data[i] = math.Sin(2*math.Pi*float64(i)/32) + math.Sin(2*math.Pi*float64(i)/4)
	}
	out := BandPass(data, 0.9, 0.3)
	if out == nil {
		t.Fatal("nil band pass output")
	}
	if len(out) != 128 {
		t.Errorf("expected 128 samples, got %d", len(out))
	}
}

func TestMovingAverage(t *testing.T) {
	data := []float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	out := MovingAverage(data, 3)
	// MA(3) at index 2: (1+2+3)/3 = 2
	if math.Abs(out[2]-2.0) > 0.001 {
		t.Errorf("MA[2] expected 2.0, got %f", out[2])
	}
	// MA(3) at index 5: (4+5+6)/3 = 5
	if math.Abs(out[5]-5.0) > 0.001 {
		t.Errorf("MA[5] expected 5.0, got %f", out[5])
	}
}

func TestMedianFilter(t *testing.T) {
	data := []float64{1, 1, 100, 1, 1} // 100 是脉冲噪声
	out := MedianFilter(data, 3)
	if out[2] != 1 {
		t.Errorf("median should remove spike: got %f at index 2", out[2])
	}
}

func TestDecimate(t *testing.T) {
	data := []float64{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}
	out := Decimate(data, 3)
	expected := []float64{0, 3, 6, 9}
	if len(out) != len(expected) {
		t.Fatalf("expected %d samples, got %d", len(expected), len(out))
	}
	for i, v := range expected {
		if out[i] != v {
			t.Errorf("out[%d]=%f, want %f", i, out[i], v)
		}
	}
}

func TestNormalize(t *testing.T) {
	data := []float64{-4, 2, 0, 3, -1}
	out := Normalize(data)
	maxAbs := 0.0
	for _, v := range out {
		a := math.Abs(v)
		if a > maxAbs {
			maxAbs = a
		}
	}
	if math.Abs(maxAbs-1.0) > 0.001 {
		t.Errorf("normalized max abs should be 1, got %f", maxAbs)
	}
}

func TestLowPass_Empty(t *testing.T) {
	if LowPass(nil, 0.5) != nil {
		t.Error("empty input should return nil")
	}
}
