// Package report 生成桥梁 SHM 分析报告（文本和 JSON 格式）。
package report

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"bridge-shm/internal/monitor"
	"bridge-shm/internal/signal"
)

// ChannelSummary 是单个通道的分析摘要。
type ChannelSummary struct {
	Label        string  `json:"label"`
	SampleRate   float64 `json:"sample_rate"`
	Samples      int     `json:"samples"`
	RMS          float64 `json:"rms"`
	Peak         float64 `json:"peak"`
	DominantFreq float64 `json:"dominant_freq"`
}

// HealthStatus 是整体健康状态汇总。
type HealthStatus struct {
	Severity    string  `json:"severity"`
	MaxShift    float64 `json:"max_shift_pct"`
	TrendSlope  float64 `json:"trend_slope"`
	AlertCount  int     `json:"alert_count"`
}

// Report 是完整分析报告。
type Report struct {
	Title    string           `json:"title"`
	Channels []ChannelSummary `json:"channels"`
	Health   *HealthStatus    `json:"health,omitempty"`
}

// NewReport 创建空报告。
func NewReport(title string) *Report {
	return &Report{Title: title}
}

// AddChannel 添加一个通道摘要。
func (r *Report) AddChannel(s signal.Series) {
	r.Channels = append(r.Channels, ChannelSummary{
		Label:        s.Label,
		SampleRate:   s.SampleRate,
		Samples:      len(s.Data),
		RMS:          signal.RMS(s),
		Peak:         signal.Peak(s),
		DominantFreq: signal.DominantFreq(s),
	})
}

// SetHealth 设置健康状态。
func (r *Report) SetHealth(alerts []monitor.Alert, trend *monitor.Trend) {
	h := &HealthStatus{}
	if len(alerts) > 0 {
		sev := monitor.MaxSeverity(alerts).String()
		h.Severity = monitor.HoldHealthLive(sev)
		h.AlertCount = len(alerts)
		for _, a := range alerts {
			if a.Shift > h.MaxShift {
				h.MaxShift = a.Shift
			}
		}
	} else {
		h.Severity = monitor.HoldHealthLive(monitor.SevNormal.String())
	}
	if trend != nil {
		h.TrendSlope = trend.Slope
	}
	r.Health = h
}

// WriteText 输出文本格式报告。
func (r *Report) WriteText(w io.Writer) {
	fmt.Fprintf(w, "=== %s ===\n\n", r.Title)
	for _, ch := range r.Channels {
		fmt.Fprintf(w, "Channel: %s\n", ch.Label)
		fmt.Fprintf(w, "  Sample Rate: %.2f Hz\n", ch.SampleRate)
		fmt.Fprintf(w, "  Samples:     %d\n", ch.Samples)
		fmt.Fprintf(w, "  RMS:         %.4f\n", ch.RMS)
		fmt.Fprintf(w, "  Peak:        %.4f\n", ch.Peak)
		fmt.Fprintf(w, "  Dominant:    %.4f Hz\n", ch.DominantFreq)
		fmt.Fprintln(w)
	}
	if r.Health != nil {
		fmt.Fprintf(w, "Health Status: %s\n", r.Health.Severity)
		fmt.Fprintf(w, "  Max Shift:   %.2f%%\n", r.Health.MaxShift)
		fmt.Fprintf(w, "  Trend Slope: %.4f Hz/unit\n", r.Health.TrendSlope)
		fmt.Fprintf(w, "  Alerts:      %d\n", r.Health.AlertCount)
	}
}

// WriteJSON 输出 JSON 格式报告。
func (r *Report) WriteJSON(w io.Writer) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(r)
}

// String 返回文本格式报告字符串。
func (r *Report) String() string {
	var b strings.Builder
	r.WriteText(&b)
	return b.String()
}

// ChannelCount 返回通道数量。
func (r *Report) ChannelCount() int {
	return len(r.Channels)
}

// FindChannel 按标签查找通道摘要。
func (r *Report) FindChannel(label string) *ChannelSummary {
	for i := range r.Channels {
		if r.Channels[i].Label == label {
			return &r.Channels[i]
		}
	}
	return nil
}
