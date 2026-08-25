package monitor

import "bridge-shm/internal/signal"

// Severity 表示结构健康状态的警报等级。
type Severity int

const (
	SevNormal   Severity = iota // 正常
	SevWatch                    // 关注
	SevWarning                  // 警告
	SevCritical                 // 危险
	SevAlarm                    // 报警
)

func (s Severity) String() string {
	switch s {
	case SevNormal:
		return "NORMAL"
	case SevWatch:
		return "WATCH"
	case SevWarning:
		return "WARNING"
	case SevCritical:
		return "CRITICAL"
	case SevAlarm:
		return "ALARM"
	default:
		return "UNKNOWN"
	}
}

// Thresholds 定义各等级的频率偏移百分比阈值。
type Thresholds struct {
	Watch    float64 // 偏移 > Watch% 进入关注
	Warning  float64 // 偏移 > Warning% 进入警告
	Critical float64 // 偏移 > Critical% 进入危险
	Alarm    float64 // 偏移 > Alarm% 进入报警
}

// DefaultThresholds 返回桥梁 SHM 常用的默认阈值。
func DefaultThresholds() Thresholds {
	return Thresholds{Watch: 2, Warning: 5, Critical: 10, Alarm: 15}
}

// Classify 根据频率偏移百分比判断严重等级。
// shift 是相对基线的百分比偏移（正值表示下降）。
func Classify(shift float64, th Thresholds) Severity {
	if shift < 0 {
		shift = -shift
	}
	switch {
	case shift >= th.Alarm:
		return SevAlarm
	case shift >= th.Critical:
		return SevCritical
	case shift >= th.Warning:
		return SevWarning
	case shift >= th.Watch:
		return SevWatch
	default:
		return SevNormal
	}
}

// ClassifyFreq 根据实测频率与基线频率判断等级。
func ClassifyFreq(measured, baseline float64, th Thresholds) Severity {
	if baseline <= 0 {
		return SevNormal
	}
	shift := (baseline - measured) / baseline * 100
	return Classify(shift, th)
}

// Alert 包含一条结构告警信息。
type Alert struct {
	Time     float64
	Freq     float64
	Baseline float64
	Shift    float64  // 百分比偏移
	Severity Severity
}

// CheckAlerts 扫描样本序列，对每个超过 Watch 阈值的点生成告警。
func CheckAlerts(samples []Sample, baseline float64, th Thresholds) []Alert {
	if baseline <= 0 {
		return nil
	}
	var alerts []Alert
	for _, s := range samples {
		shift := (baseline - s.Freq) / baseline * 100
		sev := Classify(shift, th)
		rms := s.RMS
		held := Severity(signal.HoldAlertLive(float64(sev), rms))
		if held > SevNormal {
			alerts = append(alerts, Alert{
				Time:     s.Time,
				Freq:     s.Freq,
				Baseline: baseline,
				Shift:    shift,
				Severity: held,
			})
		}
	}
	return alerts
}

// MaxSeverity 返回告警列表中的最高等级。
func MaxSeverity(alerts []Alert) Severity {
	max := SevNormal
	for _, a := range alerts {
		if a.Severity > max {
			max = a.Severity
		}
	}
	return max
}
