package server

import (
	"bytes"
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthEndpoint(t *testing.T) {
	mux := New(Config{Addr: ":8080"})
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body["status"] != "ok" {
		t.Fatalf("expected status=ok, got %q", body["status"])
	}
}

func TestAnalyzeEndpoint(t *testing.T) {
	mux := New(Config{Addr: ":8080"})

	payload := analyzeRequest{
		Series: []seriesInput{
			{Label: "test", SampleRate: 32, Data: sineWave(2, 32, 64)},
		},
	}
	body, _ := json.Marshal(payload)
	req := httptest.NewRequest(http.MethodPost, "/api/analyze", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var resp struct {
		Results []analyzeResult `json:"results"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(resp.Results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(resp.Results))
	}
	if resp.Results[0].DominantFreq < 1.5 || resp.Results[0].DominantFreq > 2.5 {
		t.Errorf("expected dominant freq ~2, got %.4f", resp.Results[0].DominantFreq)
	}
}

func TestAnalyzeEndpoint_EmptySeries(t *testing.T) {
	mux := New(Config{Addr: ":8080"})
	payload := `{"series":[]}`
	req := httptest.NewRequest(http.MethodPost, "/api/analyze", bytes.NewBufferString(payload))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestSpectrumEndpoint(t *testing.T) {
	mux := New(Config{Addr: ":8080"})
	payload := map[string]interface{}{
		"series": []seriesInput{
			{Label: "accel", SampleRate: 32, Data: sineWave(5, 32, 64)},
		},
		"window": "hann",
		"top_n":  3,
	}
	body, _ := json.Marshal(payload)
	req := httptest.NewRequest(http.MethodPost, "/api/spectrum", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestMonitorEndpoint(t *testing.T) {
	mux := New(Config{Addr: ":8080"})
	payload := monitorRequest{
		Series: []seriesInput{
			{Label: "ch1", SampleRate: 32, Data: sineWave(3, 32, 64)},
			{Label: "ch2", SampleRate: 32, Data: sineWave(3, 32, 64)},
		},
		Baseline: 3.0,
		DropPct:  5,
	}
	body, _ := json.Marshal(payload)
	req := httptest.NewRequest(http.MethodPost, "/api/monitor", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestMonitorEndpoint_NoBaseline(t *testing.T) {
	mux := New(Config{Addr: ":8080"})
	payload := `{"series":[{"label":"x","sample_rate":32,"data":[1,2,3]}],"baseline":0}`
	req := httptest.NewRequest(http.MethodPost, "/api/monitor", bytes.NewBufferString(payload))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestReportEndpoint_JSON(t *testing.T) {
	mux := New(Config{Addr: ":8080"})
	payload := map[string]interface{}{
		"series": []seriesInput{
			{Label: "s1", SampleRate: 32, Data: sineWave(2, 32, 64)},
		},
		"baseline": 2.0,
		"format":   "json",
	}
	body, _ := json.Marshal(payload)
	req := httptest.NewRequest(http.MethodPost, "/api/report", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	ct := rec.Header().Get("Content-Type")
	if ct != "application/json" {
		t.Errorf("expected application/json, got %q", ct)
	}
}

func TestReportEndpoint_Text(t *testing.T) {
	mux := New(Config{Addr: ":8080"})
	payload := map[string]interface{}{
		"series": []seriesInput{
			{Label: "s1", SampleRate: 32, Data: sineWave(2, 32, 64)},
		},
		"format": "text",
	}
	body, _ := json.Marshal(payload)
	req := httptest.NewRequest(http.MethodPost, "/api/report", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	ct := rec.Header().Get("Content-Type")
	if ct != "text/plain; charset=utf-8" {
		t.Errorf("expected text/plain, got %q", ct)
	}
}

func TestParsePort(t *testing.T) {
	if p := ParsePort(":8080"); p != 8080 {
		t.Errorf("expected 8080, got %d", p)
	}
	if p := ParsePort("0.0.0.0:9090"); p != 9090 {
		t.Errorf("expected 9090, got %d", p)
	}
}

func TestFormatAddr(t *testing.T) {
	got := FormatAddr(":8080")
	want := "http://0.0.0.0:8080"
	if got != want {
		t.Errorf("expected %q, got %q", want, got)
	}
}

func TestMethodNotAllowed(t *testing.T) {
	mux := New(Config{Addr: ":8080"})
	endpoints := []string{"/api/analyze", "/api/spectrum", "/api/monitor", "/api/report"}
	for _, ep := range endpoints {
		req := httptest.NewRequest(http.MethodGet, ep, nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusMethodNotAllowed {
			t.Errorf("%s: expected 405, got %d", ep, rec.Code)
		}
	}
}

func sineWave(freq, sampleRate float64, n int) []float64 {
	data := make([]float64, n)
	for i := range data {
		data[i] = math.Sin(2 * math.Pi * freq * float64(i) / sampleRate)
	}
	return data
}
