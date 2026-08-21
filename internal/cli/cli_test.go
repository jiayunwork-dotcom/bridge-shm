package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestRun_Help(t *testing.T) {
	var out bytes.Buffer
	code := Run([]string{"help"}, &out, &bytes.Buffer{})
	if code != 0 {
		t.Errorf("help should exit 0, got %d", code)
	}
	if !strings.Contains(out.String(), "usage") {
		t.Error("help should print usage")
	}
}

func TestRun_NoArgs(t *testing.T) {
	var errBuf bytes.Buffer
	code := Run(nil, &bytes.Buffer{}, &errBuf)
	if code != 2 {
		t.Errorf("no args should exit 2, got %d", code)
	}
}

func TestRun_Unknown(t *testing.T) {
	var errBuf bytes.Buffer
	code := Run([]string{"foobar"}, &bytes.Buffer{}, &errBuf)
	if code != 2 {
		t.Errorf("unknown cmd should exit 2, got %d", code)
	}
}

func TestCmdAnalyze_NoSeries(t *testing.T) {
	var errBuf bytes.Buffer
	code := Run([]string{"analyze"}, &bytes.Buffer{}, &errBuf)
	if code != 2 {
		t.Errorf("missing -series should exit 2, got %d", code)
	}
}

func TestCmdAnalyze_WithSeries(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := Run([]string{"analyze", "-series", "../../example/vibration.csv"}, &out, &errBuf)
	if code != 0 {
		t.Errorf("analyze should exit 0, got %d; stderr: %s", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "rms=") {
		t.Error("output should contain rms=")
	}
}

func TestCmdSpectrum_WithSeries(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := Run([]string{"spectrum", "-series", "../../example/vibration.csv"}, &out, &errBuf)
	if code != 0 {
		t.Errorf("spectrum should exit 0, got %d; stderr: %s", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "dominant=") {
		t.Error("output should contain dominant=")
	}
}

func TestCmdMonitor_NoBaseline(t *testing.T) {
	var errBuf bytes.Buffer
	code := Run([]string{"monitor", "-series", "../../example/vibration.csv"}, &bytes.Buffer{}, &errBuf)
	if code != 2 {
		t.Errorf("missing -baseline should exit 2, got %d", code)
	}
}

func TestCmdMonitor_WithBaseline(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := Run([]string{"monitor", "-series", "../../example/vibration.csv", "-baseline", "2.0"}, &out, &errBuf)
	if code != 0 {
		t.Errorf("monitor should exit 0, got %d; stderr: %s", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "trend_slope") {
		t.Error("output should contain trend_slope")
	}
}

func TestCmdReport_Text(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := Run([]string{"report", "-series", "../../example/vibration.csv"}, &out, &errBuf)
	if code != 0 {
		t.Errorf("report should exit 0, got %d; stderr: %s", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "Channel:") {
		t.Error("text report should contain Channel:")
	}
}

func TestCmdReport_JSON(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := Run([]string{"report", "-series", "../../example/vibration.csv", "-json"}, &out, &errBuf)
	if code != 0 {
		t.Errorf("report json should exit 0, got %d; stderr: %s", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "\"title\"") {
		t.Error("json report should contain title key")
	}
}
