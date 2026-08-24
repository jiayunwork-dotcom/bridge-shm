package modal

import (
	"math"
	"testing"

	"bridge-shm/internal/signal"
)

func sineSeries(freq, sampleRate float64, n int) signal.Series {
	data := make([]float64, n)
	for i := range data {
		data[i] = math.Sin(2 * math.Pi * freq * float64(i) / sampleRate)
	}
	return signal.Series{Label: "test", SampleRate: sampleRate, Data: data}
}

func TestFRF_UnitSystem(t *testing.T) {
	s := sineSeries(5, 64, 128)
	points := FRF(s, s)
	if points == nil {
		t.Fatal("nil FRF")
	}
	peak := FRFPeakFreq(points)
	if math.Abs(peak-5.0) > 1.5 {
		t.Errorf("expected peak near 5Hz, got %f", peak)
	}
}

func TestFRF_Empty(t *testing.T) {
	empty := signal.Series{}
	if FRF(empty, empty) != nil {
		t.Error("empty should return nil")
	}
}

func TestFRFBandwidth(t *testing.T) {
	n := 256
	sr := 64.0
	input := sineSeries(8, sr, n)
	output := signal.Series{Label: "out", SampleRate: sr, Data: make([]float64, n)}
	for i := range output.Data {
		output.Data[i] = input.Data[i] * 10
	}
	points := FRF(input, output)
	bw := FRFBandwidth(points)
	if bw < 0 {
		t.Errorf("bandwidth should be non-negative, got %f", bw)
	}
}

func TestDampingFromBandwidth(t *testing.T) {
	// BW=1Hz, fn=10Hz → zeta = 0.05
	zeta := DampingFromBandwidth(1.0, 10.0)
	if math.Abs(zeta-0.05) > 0.001 {
		t.Errorf("expected zeta=0.05, got %f", zeta)
	}
}

func TestCoherence_Same(t *testing.T) {
	s := sineSeries(3, 32, 64)
	coh := Coherence(s, s)
	if coh == nil {
		t.Fatal("nil coherence")
	}
	k := 6
	if k < len(coh) && coh[k] < 0.99 {
		t.Errorf("coherence[%d]=%f at signal freq, expected ~1", k, coh[k])
	}
}

func TestCoherence_Uncorrelated(t *testing.T) {
	x := sineSeries(3, 32, 64)
	y := sineSeries(7, 32, 64)
	coh := Coherence(x, y)
	if coh == nil {
		t.Fatal("nil coherence")
	}
	lowCount := 0
	for _, c := range coh {
		if c < 0.5 {
			lowCount++
		}
	}
	if lowCount == 0 {
		t.Error("expected some low coherence points for unrelated signals")
	}
}
