// Package server exposes bridge-shm analysis via HTTP/JSON endpoints.
package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"bridge-shm/internal/monitor"
	"bridge-shm/internal/report"
	"bridge-shm/internal/signal"
	"bridge-shm/internal/spectrum"
)

// Config holds server configuration.
type Config struct {
	Addr string
}

// New creates a configured http.ServeMux with all routes registered.
func New(cfg Config) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", handleHealth)
	mux.HandleFunc("/api/analyze", handleAnalyze)
	mux.HandleFunc("/api/spectrum", handleSpectrum)
	mux.HandleFunc("/api/monitor", handleMonitor)
	mux.HandleFunc("/api/report", handleReport)
	return mux
}

// ListenAndServe starts the HTTP server.
func ListenAndServe(cfg Config) error {
	mux := New(cfg)
	return http.ListenAndServe(cfg.Addr, mux)
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

// analyzeRequest is the JSON body for /api/analyze.
type analyzeRequest struct {
	Series []seriesInput `json:"series"`
}

type seriesInput struct {
	Label      string    `json:"label"`
	SampleRate float64   `json:"sample_rate"`
	Data       []float64 `json:"data"`
}

type analyzeResult struct {
	Label        string  `json:"label"`
	SampleRate   float64 `json:"sample_rate"`
	RMS          float64 `json:"rms"`
	Peak         float64 `json:"peak"`
	DominantFreq float64 `json:"dominant_freq"`
}

func handleAnalyze(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httpError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var req analyzeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}
	if len(req.Series) == 0 {
		httpError(w, http.StatusBadRequest, "series array is empty")
		return
	}
	results := make([]analyzeResult, 0, len(req.Series))
	for _, si := range req.Series {
		s := toSeries(si)
		results = append(results, analyzeResult{
			Label:        s.Label,
			SampleRate:   s.SampleRate,
			RMS:          signal.RMS(s),
			Peak:         signal.Peak(s),
			DominantFreq: signal.DominantFreq(s),
		})
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"results": results})
}

type spectrumResult struct {
	Label      string        `json:"label"`
	Dominant   float64       `json:"dominant_freq"`
	TotalPower float64       `json:"total_power"`
	Centroid   float64       `json:"centroid"`
	Bandwidth  float64       `json:"bandwidth"`
	Peaks      []peakResult  `json:"peaks,omitempty"`
}

type peakResult struct {
	Freq  float64 `json:"freq"`
	Power float64 `json:"power"`
}

func handleSpectrum(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httpError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var req struct {
		Series []seriesInput `json:"series"`
		Window string        `json:"window"`
		TopN   int           `json:"top_n"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}
	if len(req.Series) == 0 {
		httpError(w, http.StatusBadRequest, "series array is empty")
		return
	}
	if req.TopN <= 0 {
		req.TopN = 5
	}
	wfn := resolveWindow(req.Window)
	results := make([]spectrumResult, 0, len(req.Series))
	for _, si := range req.Series {
		s := toSeries(si)
		psd := spectrum.PSDWindowed(s, wfn)
		sr := spectrumResult{
			Label:      s.Label,
			Dominant:   spectrum.DominantFreqFromPSD(psd),
			TotalPower: spectrum.TotalPower(psd),
			Centroid:   spectrum.SpectralCentroid(psd),
			Bandwidth:  spectrum.SpectralBandwidth(psd),
		}
		peaks := topPeaks(psd, req.TopN)
		for _, p := range peaks {
			sr.Peaks = append(sr.Peaks, peakResult{Freq: p.Freq, Power: p.Power})
		}
		results = append(results, sr)
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"results": results})
}

type monitorRequest struct {
	Series   []seriesInput `json:"series"`
	Baseline float64       `json:"baseline"`
	DropPct  float64       `json:"drop_pct"`
}

type monitorResult struct {
	TrendSlope  float64       `json:"trend_slope"`
	RSquared    float64       `json:"r_squared"`
	AlertCount  int           `json:"alert_count"`
	MaxSeverity string        `json:"max_severity"`
	Alerts      []alertResult `json:"alerts,omitempty"`
	Warning     bool          `json:"warning"`
}

type alertResult struct {
	Time     float64 `json:"time"`
	Freq     float64 `json:"freq"`
	Shift    float64 `json:"shift_pct"`
	Severity string  `json:"severity"`
}

func handleMonitor(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httpError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var req monitorRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}
	if len(req.Series) == 0 {
		httpError(w, http.StatusBadRequest, "series array is empty")
		return
	}
	if req.Baseline <= 0 {
		httpError(w, http.StatusBadRequest, "baseline must be > 0")
		return
	}
	if req.DropPct <= 0 {
		req.DropPct = 5
	}

	samples := make([]monitor.Sample, len(req.Series))
	for i, si := range req.Series {
		s := toSeries(si)
		samples[i] = monitor.Sample{
			Time: float64(i),
			Freq: signal.DominantFreq(s),
			RMS:  signal.RMS(s),
		}
	}

	trend := monitor.LinearTrend(samples)
	th := monitor.DefaultThresholds()
	alerts := monitor.CheckAlerts(samples, req.Baseline, th)

	res := monitorResult{
		TrendSlope: trend.Slope,
		RSquared:   trend.RSquared,
		AlertCount: len(alerts),
	}
	if len(alerts) > 0 {
		res.MaxSeverity = monitor.MaxSeverity(alerts).String()
		for _, a := range alerts {
			res.Alerts = append(res.Alerts, alertResult{
				Time:     a.Time,
				Freq:     a.Freq,
				Shift:    a.Shift,
				Severity: a.Severity.String(),
			})
		}
	} else {
		res.MaxSeverity = "NORMAL"
	}

	if len(req.Series) > 0 {
		s0 := toSeries(req.Series[0])
		f1 := signal.DominantFreq(s0)
		res.Warning = monitor.Warn(f1, req.Baseline, req.DropPct)
	}

	writeJSON(w, http.StatusOK, res)
}

func handleReport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httpError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var req struct {
		Series   []seriesInput `json:"series"`
		Baseline float64       `json:"baseline"`
		Format   string        `json:"format"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}
	if len(req.Series) == 0 {
		httpError(w, http.StatusBadRequest, "series array is empty")
		return
	}

	rpt := report.NewReport("Bridge SHM Analysis")
	seriesList := make([]signal.Series, 0, len(req.Series))
	for _, si := range req.Series {
		s := toSeries(si)
		seriesList = append(seriesList, s)
		rpt.AddChannel(s)
	}

	if req.Baseline > 0 {
		samples := make([]monitor.Sample, len(seriesList))
		for i, s := range seriesList {
			samples[i] = monitor.Sample{Time: float64(i), Freq: signal.DominantFreq(s)}
		}
		trend := monitor.LinearTrend(samples)
		alerts := monitor.CheckAlerts(samples, req.Baseline, monitor.DefaultThresholds())
		rpt.SetHealth(alerts, trend)
	}

	if strings.EqualFold(req.Format, "text") {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		rpt.WriteText(w)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	rpt.WriteJSON(w)
}

func toSeries(si seriesInput) signal.Series {
	return signal.Series{
		Label:      si.Label,
		SampleRate: si.SampleRate,
		Data:       si.Data,
	}
}

func resolveWindow(name string) signal.WindowFunc {
	switch strings.ToLower(name) {
	case "hamming":
		return signal.Hamming
	case "blackman":
		return signal.Blackman
	case "rect", "rectangular":
		return signal.Rectangular
	default:
		return signal.Hann
	}
}

func topPeaks(psd []spectrum.PSDPoint, n int) []spectrum.PSDPoint {
	if n > len(psd) {
		n = len(psd)
	}
	sorted := make([]spectrum.PSDPoint, len(psd))
	copy(sorted, psd)
	for i := 0; i < n; i++ {
		for j := i + 1; j < len(sorted); j++ {
			if sorted[j].Power > sorted[i].Power {
				sorted[i], sorted[j] = sorted[j], sorted[i]
			}
		}
	}
	return sorted[:n]
}

func httpError(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

func writeJSON(w http.ResponseWriter, code int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.Encode(v)
}

// ParsePort extracts port number from addr string like ":8080".
func ParsePort(addr string) int {
	parts := strings.Split(addr, ":")
	if len(parts) < 2 {
		return 0
	}
	p, _ := strconv.Atoi(parts[len(parts)-1])
	return p
}

// FormatAddr produces a display-friendly address.
func FormatAddr(addr string) string {
	port := ParsePort(addr)
	if port == 0 {
		return addr
	}
	return fmt.Sprintf("http://0.0.0.0:%d", port)
}
