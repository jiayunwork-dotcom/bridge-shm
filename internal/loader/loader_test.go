package loader

import (
	"math"
	"strings"
	"testing"
)

func TestLoadLong(t *testing.T) {
	csv := "label,samplerate,value\naccel,32,0.5\naccel,32,0.7\nstrain,32,0.1\n"
	series, err := Load(strings.NewReader(csv), nil)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(series) != 2 {
		t.Fatalf("expected 2 series, got %d", len(series))
	}
	if series[0].Label != "accel" {
		t.Errorf("first label: %s", series[0].Label)
	}
	if len(series[0].Data) != 2 {
		t.Errorf("accel should have 2 points, got %d", len(series[0].Data))
	}
}

func TestLoadLong_NoHeader(t *testing.T) {
	csv := "accel,32,0.5\naccel,32,0.7\n"
	series, err := Load(strings.NewReader(csv), nil)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(series[0].Data) != 2 {
		t.Errorf("expected 2 points, got %d", len(series[0].Data))
	}
}

func TestLoadWide(t *testing.T) {
	csv := "ch1,ch2\n1.0,2.0\n3.0,4.0\n5.0,6.0\n"
	opts := &Options{Format: FormatWide, SampleRate: 100}
	series, err := Load(strings.NewReader(csv), opts)
	if err != nil {
		t.Fatalf("load wide: %v", err)
	}
	if len(series) != 2 {
		t.Fatalf("expected 2 channels, got %d", len(series))
	}
	if series[0].Label != "ch1" {
		t.Errorf("expected ch1, got %s", series[0].Label)
	}
	if len(series[0].Data) != 3 {
		t.Errorf("expected 3 rows, got %d", len(series[0].Data))
	}
}

func TestLoadWide_NoSampleRate(t *testing.T) {
	csv := "ch1\n1.0\n"
	opts := &Options{Format: FormatWide}
	_, err := Load(strings.NewReader(csv), opts)
	if err == nil {
		t.Error("expected error when SampleRate not set")
	}
}

func TestLoadSingle(t *testing.T) {
	csv := "0.1\n0.2\n0.3\n0.4\n"
	opts := &Options{Format: FormatSingle, SampleRate: 50}
	series, err := Load(strings.NewReader(csv), opts)
	if err != nil {
		t.Fatalf("load single: %v", err)
	}
	if len(series) != 1 || len(series[0].Data) != 4 {
		t.Errorf("expected 1 series with 4 points, got %d series", len(series))
	}
	if series[0].SampleRate != 50 {
		t.Errorf("sample rate: got %f, want 50", series[0].SampleRate)
	}
}

func TestLoadSingle_SkipHeader(t *testing.T) {
	csv := "value\n1.0\n2.0\n"
	opts := &Options{Format: FormatSingle, SampleRate: 10, SkipHeader: true}
	series, err := Load(strings.NewReader(csv), opts)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(series[0].Data) != 2 {
		t.Errorf("expected 2 data points after skip header, got %d", len(series[0].Data))
	}
}

func TestInferSampleRate(t *testing.T) {
	// dt = 0.01 → sr = 100
	ts := []float64{0, 0.01, 0.02, 0.03, 0.04}
	sr := InferSampleRate(ts)
	if math.Abs(sr-100) > 0.1 {
		t.Errorf("expected sr=100, got %f", sr)
	}
}

func TestInferSampleRate_TooFew(t *testing.T) {
	if InferSampleRate([]float64{0}) != 0 {
		t.Error("single timestamp should return 0")
	}
}

func TestLoadLong_Empty(t *testing.T) {
	csv := "label,samplerate,value\n"
	_, err := Load(strings.NewReader(csv), nil)
	if err == nil {
		t.Error("expected error for empty data")
	}
}
