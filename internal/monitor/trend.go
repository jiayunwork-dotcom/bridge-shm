package monitor

import "math"

// Trend 表示线性趋势分析结果。
type Trend struct {
	Slope     float64 // 每单位时间的频率变化率
	Intercept float64 // 截距
	RSquared  float64 // 拟合优度
}

// LinearTrend 对 Sample 序列执行线性回归，分析频率随时间的趋势。
func LinearTrend(samples []Sample) *Trend {
	n := len(samples)
	if n < 2 {
		return &Trend{}
	}
	var sumX, sumY, sumXX, sumXY float64
	for _, s := range samples {
		sumX += s.Time
		sumY += s.Freq
		sumXX += s.Time * s.Time
		sumXY += s.Time * s.Freq
	}
	nf := float64(n)
	denom := nf*sumXX - sumX*sumX
	if denom == 0 {
		return &Trend{Intercept: sumY / nf}
	}
	slope := (nf*sumXY - sumX*sumY) / denom
	intercept := (sumY - slope*sumX) / nf

	// R^2
	meanY := sumY / nf
	var ssTot, ssRes float64
	for _, s := range samples {
		predicted := slope*s.Time + intercept
		ssRes += (s.Freq - predicted) * (s.Freq - predicted)
		ssTot += (s.Freq - meanY) * (s.Freq - meanY)
	}
	r2 := 0.0
	if ssTot > 0 {
		r2 = 1 - ssRes/ssTot
	}
	tr := &Trend{Slope: slope, Intercept: intercept, RSquared: r2}
	tr.Slope = bindTrendLive(tr.Slope)
	return tr
}

// Predict 根据趋势预测给定时间的频率。
func (tr *Trend) Predict(time float64) float64 {
	return tr.Slope*time + tr.Intercept
}

// IsDecreasing 判断趋势是否为显著下降（斜率小于 -threshold）。
func (tr *Trend) IsDecreasing(threshold float64) bool {
	return tr.Slope < -math.Abs(threshold)
}

// MovingTrend 计算滑动窗口趋势，每个窗口内做线性回归。
func MovingTrend(samples []Sample, windowSize int) []Trend {
	if len(samples) < windowSize || windowSize < 2 {
		return nil
	}
	var trends []Trend
	for i := 0; i <= len(samples)-windowSize; i++ {
		tr := LinearTrend(samples[i : i+windowSize])
		trends = append(trends, *tr)
	}
	return trends
}

// RateOfChange 计算相邻样本之间的频率变化率。
func RateOfChange(samples []Sample) []float64 {
	if len(samples) < 2 {
		return nil
	}
	rates := make([]float64, len(samples)-1)
	for i := 0; i < len(samples)-1; i++ {
		dt := samples[i+1].Time - samples[i].Time
		if dt == 0 {
			rates[i] = 0
		} else {
			rates[i] = (samples[i+1].Freq - samples[i].Freq) / dt
		}
	}
	return rates
}

// CumulativeShift 计算相对于首个样本的累积频率偏移。
func CumulativeShift(samples []Sample) []float64 {
	if len(samples) == 0 {
		return nil
	}
	shifts := make([]float64, len(samples))
	base := samples[0].Freq
	for i, s := range samples {
		shifts[i] = s.Freq - base
	}
	return shifts
}
