package monitor

import (
	"math"
	"testing"
)

func TestBuildBaseline(t *testing.T) {
	samples := []Sample{
		{Freq: 10, RMS: 0.5},
		{Freq: 10.2, RMS: 0.52},
		{Freq: 9.8, RMS: 0.48},
	}
	b := BuildBaseline(samples)
	if b.Count != 3 {
		t.Errorf("count: %d", b.Count)
	}
	if math.Abs(b.MeanFreq-10.0) > 0.1 {
		t.Errorf("mean freq expected ~10, got %f", b.MeanFreq)
	}
	if b.StdFreq <= 0 {
		t.Error("std freq should be > 0")
	}
}

func TestBaseline_FreqDeviation(t *testing.T) {
	b := &Baseline{MeanFreq: 10, StdFreq: 0.5}
	dev := b.FreqDeviation(9)
	// (10-9)/0.5 = 2
	if math.Abs(dev-2.0) > 0.001 {
		t.Errorf("deviation expected 2.0, got %f", dev)
	}
}

func TestBaseline_IsAnomaly(t *testing.T) {
	b := &Baseline{MeanFreq: 10, StdFreq: 0.5}
	s := Sample{Freq: 8.5} // (10-8.5)/0.5 = 3
	if !b.IsAnomaly(s, 2.5) {
		t.Error("expected anomaly for 3-sigma deviation")
	}
	normal := Sample{Freq: 9.8} // (10-9.8)/0.5 = 0.4
	if b.IsAnomaly(normal, 2.5) {
		t.Error("should not be anomaly for small deviation")
	}
}

func TestBaseline_HealthScore(t *testing.T) {
	b := &Baseline{MeanFreq: 10}
	score := b.HealthScore(10)
	if score != 100 {
		t.Errorf("exact match should be 100, got %f", score)
	}
	score2 := b.HealthScore(9)
	// 10% shift → score = 100 - 10*5 = 50
	if math.Abs(score2-50) > 0.1 {
		t.Errorf("10%% shift score expected 50, got %f", score2)
	}
}

func TestBaseline_FreqShiftPct(t *testing.T) {
	b := &Baseline{MeanFreq: 10}
	pct := b.FreqShiftPct(9)
	if math.Abs(pct-10.0) > 0.001 {
		t.Errorf("expected 10%%, got %f", pct)
	}
}

func TestBuildBaseline_Empty(t *testing.T) {
	b := BuildBaseline(nil)
	if b.Count != 0 || b.MeanFreq != 0 {
		t.Error("empty baseline should be zeroed")
	}
}
