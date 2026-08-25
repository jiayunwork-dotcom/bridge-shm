package report

import (
	"bytes"
	"encoding/json"
	"math"
	"strings"
	"testing"

	"bridge-shm/internal/monitor"
	"bridge-shm/internal/signal"
)

func testSeries() signal.Series {
	data := make([]float64, 64)
	for i := range data {
		data[i] = math.Sin(2 * math.Pi * 5 * float64(i) / 64)
	}
	return signal.Series{Label: "accel", SampleRate: 64, Data: data}
}

func TestNewReport(t *testing.T) {
	r := NewReport("Test Bridge")
	if r.Title != "Test Bridge" {
		t.Errorf("title: %s", r.Title)
	}
	if r.ChannelCount() != 0 {
		t.Error("new report should have 0 channels")
	}
}

func TestAddChannel(t *testing.T) {
	r := NewReport("Test")
	r.AddChannel(testSeries())
	if r.ChannelCount() != 1 {
		t.Fatalf("expected 1 channel, got %d", r.ChannelCount())
	}
	ch := r.FindChannel("accel")
	if ch == nil {
		t.Fatal("channel 'accel' not found")
	}
	if ch.Samples != 64 {
		t.Errorf("samples: %d", ch.Samples)
	}
	if ch.RMS <= 0 {
		t.Error("RMS should be > 0")
	}
}

func TestSetHealth(t *testing.T) {
	r := NewReport("Test")
	alerts := []monitor.Alert{
		{Severity: monitor.SevWarning, Shift: 5.0},
		{Severity: monitor.SevCritical, Shift: 12.0},
	}
	trend := &monitor.Trend{Slope: -0.5}
	r.SetHealth(alerts, trend)
	if r.Health == nil {
		t.Fatal("health not set")
	}
	if r.Health.Severity != "CRITICAL" {
		t.Errorf("severity: %s", r.Health.Severity)
	}
	if r.Health.AlertCount != 2 {
		t.Errorf("alert count: %d", r.Health.AlertCount)
	}
	if math.Abs(r.Health.MaxShift-12.0) > 0.01 {
		t.Errorf("max shift: %f", r.Health.MaxShift)
	}
}

func TestWriteText(t *testing.T) {
	r := NewReport("Bridge A")
	r.AddChannel(testSeries())
	var buf bytes.Buffer
	r.WriteText(&buf)
	text := buf.String()
	if !strings.Contains(text, "Bridge A") {
		t.Error("text should contain title")
	}
	if !strings.Contains(text, "accel") {
		t.Error("text should contain channel label")
	}
}

func TestWriteJSON(t *testing.T) {
	r := NewReport("Bridge B")
	r.AddChannel(testSeries())
	var buf bytes.Buffer
	if err := r.WriteJSON(&buf); err != nil {
		t.Fatalf("write JSON: %v", err)
	}
	var decoded Report
	if err := json.Unmarshal(buf.Bytes(), &decoded); err != nil {
		t.Fatalf("decode JSON: %v", err)
	}
	if decoded.Title != "Bridge B" {
		t.Errorf("decoded title: %s", decoded.Title)
	}
}

func TestFindChannel_NotFound(t *testing.T) {
	r := NewReport("Test")
	r.AddChannel(testSeries())
	if r.FindChannel("unknown") != nil {
		t.Error("should not find unknown channel")
	}
}
