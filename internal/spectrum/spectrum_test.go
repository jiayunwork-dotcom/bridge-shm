package spectrum

import (
	"math"
	"testing"

	"bridge-shm/internal/signal"
)

func sineSeries(freq, sr float64, n int) signal.Series {
	data := make([]float64, n)
	for i := range data {
		data[i] = math.Sin(2 * math.Pi * freq * float64(i) / sr)
	}
	return signal.Series{Label: "test", SampleRate: sr, Data: data}
}

func TestPSD_DominantFreq(t *testing.T) {
	s := sineSeries(5, 64, 128)
	psd := PSD(s)
	if psd == nil {
		t.Fatal("nil PSD")
	}
	df := DominantFreqFromPSD(psd)
	if math.Abs(df-5.0) > 1.0 {
		t.Errorf("dominant freq expected ~5Hz, got %f", df)
	}
}

func TestPSD_TotalPower(t *testing.T) {
	s := sineSeries(3, 32, 64)
	psd := PSD(s)
	tp := TotalPower(psd)
	if tp < 0.1 || tp > 2.0 {
		t.Errorf("total power out of expected range: %f", tp)
	}
}

func TestBandPower(t *testing.T) {
	s := sineSeries(5, 64, 128)
	psd := PSD(s)
	bp := BandPower(psd, 4, 6)
	tp := TotalPower(psd)
	if bp < tp*0.5 {
		t.Errorf("band power at signal freq should dominate: bp=%f, total=%f", bp, tp)
	}
}

func TestPSDWindowed(t *testing.T) {
	s := sineSeries(5, 64, 128)
	psd := PSDWindowed(s, signal.Hann)
	if psd == nil {
		t.Fatal("nil windowed PSD")
	}
	df := DominantFreqFromPSD(psd)
	if math.Abs(df-5.0) > 1.5 {
		t.Errorf("windowed PSD dominant freq expected ~5Hz, got %f", df)
	}
}

func TestSmooth(t *testing.T) {
	s := sineSeries(5, 64, 128)
	psd := PSD(s)
	smoothed := Smooth(psd, 5)
	if len(smoothed) != len(psd) {
		t.Errorf("smoothed length mismatch: %d vs %d", len(smoothed), len(psd))
	}
}

func TestSpectralCentroid(t *testing.T) {
	s := sineSeries(5, 64, 128)
	psd := PSD(s)
	centroid := SpectralCentroid(psd)
	if math.Abs(centroid-5.0) > 2.0 {
		t.Errorf("centroid expected ~5Hz, got %f", centroid)
	}
}

func TestSpectralBandwidth(t *testing.T) {
	s := sineSeries(5, 64, 128)
	psd := PSD(s)
	bw := SpectralBandwidth(psd)
	if bw > 5.0 {
		t.Errorf("bandwidth for pure sine should be narrow, got %f", bw)
	}
}

func TestPSD_Empty(t *testing.T) {
	empty := signal.Series{}
	if PSD(empty) != nil {
		t.Error("empty series should return nil PSD")
	}
}
