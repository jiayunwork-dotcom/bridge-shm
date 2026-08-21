package cli

import (
	"flag"
	"fmt"
	"io"
	"strings"

	"bridge-shm/internal/modal"
	"bridge-shm/internal/monitor"
	"bridge-shm/internal/report"
	"bridge-shm/internal/signal"
	"bridge-shm/internal/spectrum"
)

func cmdAnalyze(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("analyze", flag.ContinueOnError)
	fs.SetOutput(stderr)
	seriesPath := fs.String("series", "", "path to sensor CSV")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	path, ok := openSeries(*seriesPath, stderr)
	if !ok {
		return 2
	}
	series, err := signal.ParseSeries(path)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	for _, s := range series {
		fmt.Fprintf(stdout, "series=%s samplerate=%.2f rms=%.4f peak=%.4f dominant_freq=%.4f\n",
			s.Label, s.SampleRate, signal.RMS(s), signal.Peak(s), signal.DominantFreq(s))
	}
	for _, s := range series {
		if strings.Contains(strings.ToLower(s.Label), "decay") {
			fmt.Fprintf(stdout, "decay_label=%s damping_ratio=%.4f\n", s.Label, modal.DampingRatio(s))
		}
	}
	return 0
}

func cmdSpectrum(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("spectrum", flag.ContinueOnError)
	fs.SetOutput(stderr)
	seriesPath := fs.String("series", "", "path to sensor CSV")
	windowName := fs.String("window", "hann", "window function: hann|hamming|blackman|rect")
	topN := fs.Int("top", 5, "show top N frequency peaks")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	path, ok := openSeries(*seriesPath, stderr)
	if !ok {
		return 2
	}
	series, err := signal.ParseSeries(path)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	wfn := resolveWindow(*windowName)
	for _, s := range series {
		psd := spectrum.PSDWindowed(s, wfn)
		domFreq := spectrum.DominantFreqFromPSD(psd)
		totalPow := spectrum.TotalPower(psd)
		centroid := spectrum.SpectralCentroid(psd)
		bw := spectrum.SpectralBandwidth(psd)
		fmt.Fprintf(stdout, "series=%s dominant=%.4f total_power=%.4f centroid=%.4f bandwidth=%.4f\n",
			s.Label, domFreq, totalPow, centroid, bw)
		// Top N peaks
		if *topN > 0 && len(psd) > 0 {
			peaks := topPeaks(psd, *topN)
			for i, p := range peaks {
				fmt.Fprintf(stdout, "  peak[%d] freq=%.4f power=%.6f\n", i, p.Freq, p.Power)
			}
		}
	}
	return 0
}

func cmdMonitor(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("monitor", flag.ContinueOnError)
	fs.SetOutput(stderr)
	seriesPath := fs.String("series", "", "path to sensor CSV")
	baseline := fs.Float64("baseline", 0, "baseline natural frequency (Hz)")
	dropPct := fs.Float64("drop", 5, "drop percentage for warning")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	path, ok := openSeries(*seriesPath, stderr)
	if !ok {
		return 2
	}
	if *baseline <= 0 {
		fmt.Fprintln(stderr, "error: -baseline is required and must be > 0")
		return 2
	}
	series, err := signal.ParseSeries(path)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	// 构造 Monitor 样本
	samples := make([]monitor.Sample, len(series))
	for i, s := range series {
		samples[i] = monitor.Sample{
			Time: float64(i),
			Freq: signal.DominantFreq(s),
			RMS:  signal.RMS(s),
		}
	}
	// 趋势分析
	trend := monitor.LinearTrend(samples)
	fmt.Fprintf(stdout, "trend_slope=%.4f r_squared=%.4f\n", trend.Slope, trend.RSquared)

	// 告警
	th := monitor.DefaultThresholds()
	alerts := monitor.CheckAlerts(samples, *baseline, th)
	if len(alerts) > 0 {
		fmt.Fprintf(stdout, "alerts=%d max_severity=%s\n", len(alerts), monitor.MaxSeverity(alerts))
		for _, a := range alerts {
			fmt.Fprintf(stdout, "  t=%.1f freq=%.4f shift=%.2f%% severity=%s\n",
				a.Time, a.Freq, a.Shift, a.Severity)
		}
	} else {
		fmt.Fprintln(stdout, "status=NORMAL no alerts")
	}

	// 旧式频率下降告警
	if len(series) > 0 {
		f1 := signal.DominantFreq(series[0])
		if monitor.Warn(f1, *baseline, *dropPct) {
			fmt.Fprintf(stdout, "WARNING: frequency dropped beyond %.2f%%\n", *dropPct)
		}
	}
	return 0
}

func cmdReport(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("report", flag.ContinueOnError)
	fs.SetOutput(stderr)
	seriesPath := fs.String("series", "", "path to sensor CSV")
	jsonFlag := fs.Bool("json", false, "output JSON format")
	baseline := fs.Float64("baseline", 0, "baseline frequency for health assessment")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	path, ok := openSeries(*seriesPath, stderr)
	if !ok {
		return 2
	}
	series, err := signal.ParseSeries(path)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	rpt := report.NewReport("Bridge SHM Analysis")
	for _, s := range series {
		rpt.AddChannel(s)
	}
	if *baseline > 0 {
		samples := make([]monitor.Sample, len(series))
		for i, s := range series {
			samples[i] = monitor.Sample{Time: float64(i), Freq: signal.DominantFreq(s)}
		}
		trend := monitor.LinearTrend(samples)
		alerts := monitor.CheckAlerts(samples, *baseline, monitor.DefaultThresholds())
		rpt.SetHealth(alerts, trend)
	}
	if *jsonFlag {
		if err := rpt.WriteJSON(stdout); err != nil {
			fmt.Fprintf(stderr, "error: %v\n", err)
			return 1
		}
	} else {
		rpt.WriteText(stdout)
	}
	return 0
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
	// 简单排序取 top N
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
