package monitor

import "testing"

func TestClassify_Normal(t *testing.T) {
	th := DefaultThresholds()
	if Classify(1.0, th) != SevNormal {
		t.Error("1% shift should be NORMAL")
	}
}

func TestClassify_Watch(t *testing.T) {
	th := DefaultThresholds()
	if Classify(3.0, th) != SevWatch {
		t.Error("3% shift should be WATCH")
	}
}

func TestClassify_Warning(t *testing.T) {
	th := DefaultThresholds()
	if Classify(7.0, th) != SevWarning {
		t.Error("7% shift should be WARNING")
	}
}

func TestClassify_Critical(t *testing.T) {
	th := DefaultThresholds()
	if Classify(12.0, th) != SevCritical {
		t.Error("12% shift should be CRITICAL")
	}
}

func TestClassify_Alarm(t *testing.T) {
	th := DefaultThresholds()
	if Classify(20.0, th) != SevAlarm {
		t.Error("20% shift should be ALARM")
	}
}

func TestClassifyFreq(t *testing.T) {
	th := DefaultThresholds()
	// baseline=10, measured=9 → 10% drop → CRITICAL
	sev := ClassifyFreq(9.0, 10.0, th)
	if sev != SevCritical {
		t.Errorf("expected CRITICAL, got %s", sev)
	}
}

func TestCheckAlerts(t *testing.T) {
	th := DefaultThresholds()
	samples := []Sample{
		{Time: 0, Freq: 10.0}, // 0% shift → NORMAL
		{Time: 1, Freq: 9.4},  // 6% → WARNING
		{Time: 2, Freq: 8.5},  // 15% → ALARM
		{Time: 3, Freq: 9.7},  // 3% → WATCH
	}
	alerts := CheckAlerts(samples, 10.0, th)
	if len(alerts) != 3 {
		t.Fatalf("expected 3 alerts, got %d", len(alerts))
	}
}

func TestMaxSeverity(t *testing.T) {
	alerts := []Alert{
		{Severity: SevWatch},
		{Severity: SevAlarm},
		{Severity: SevWarning},
	}
	if MaxSeverity(alerts) != SevAlarm {
		t.Error("expected ALARM as max severity")
	}
}

func TestSeverity_String(t *testing.T) {
	tests := []struct {
		sev Severity
		str string
	}{
		{SevNormal, "NORMAL"},
		{SevWatch, "WATCH"},
		{SevWarning, "WARNING"},
		{SevCritical, "CRITICAL"},
		{SevAlarm, "ALARM"},
	}
	for _, tt := range tests {
		if tt.sev.String() != tt.str {
			t.Errorf("%d.String() = %q, want %q", tt.sev, tt.sev.String(), tt.str)
		}
	}
}
