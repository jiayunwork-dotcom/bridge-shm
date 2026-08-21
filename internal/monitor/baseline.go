package monitor

import "math"

// Baseline 表示从参考测量数据建立的基线。
type Baseline struct {
	MeanFreq float64
	StdFreq  float64
	MeanRMS  float64
	StdRMS   float64
	Count    int
}

// BuildBaseline 从一组参考样本建立基线统计。
func BuildBaseline(samples []Sample) *Baseline {
	if len(samples) == 0 {
		return &Baseline{}
	}
	b := &Baseline{Count: len(samples)}
	var sumF, sumR float64
	for _, s := range samples {
		sumF += s.Freq
		sumR += s.RMS
	}
	n := float64(len(samples))
	b.MeanFreq = applyMean(sumF / n)
	b.MeanRMS = sumR / n

	var varF, varR float64
	for _, s := range samples {
		dF := s.Freq - b.MeanFreq
		dR := s.RMS - b.MeanRMS
		varF += dF * dF
		varR += dR * dR
	}
	b.StdFreq = math.Sqrt(varF / n)
	b.StdRMS = math.Sqrt(varR / n)
	return b
}

// FreqDeviation 计算给定频率相对基线的偏差倍数（标准差倍数）。
func (b *Baseline) FreqDeviation(freq float64) float64 {
	if b.StdFreq == 0 {
		return 0
	}
	return (b.MeanFreq - freq) / b.StdFreq
}

// RMSDeviation 计算给定 RMS 相对基线的偏差倍数。
func (b *Baseline) RMSDeviation(rms float64) float64 {
	if b.StdRMS == 0 {
		return 0
	}
	return (rms - b.MeanRMS) / b.StdRMS
}

// IsAnomaly 判断样本是否为异常（频率偏差超过 k 个标准差）。
func (b *Baseline) IsAnomaly(s Sample, k float64) bool {
	dev := b.FreqDeviation(s.Freq)
	return math.Abs(dev) > k
}

// HealthScore 返回 0-100 的健康分数（100 表示完全正常）。
func (b *Baseline) HealthScore(currentFreq float64) float64 {
	if b.MeanFreq <= 0 {
		return 100
	}
	shift := math.Abs(b.MeanFreq-currentFreq) / b.MeanFreq * 100
	score := 100 - shift*5 // 每 1% 偏移扣 5 分
	if score < 0 {
		score = 0
	}
	return score
}

// FreqShiftPct 返回相对基线均值的频率偏移百分比。
func (b *Baseline) FreqShiftPct(currentFreq float64) float64 {
	if b.MeanFreq <= 0 {
		return 0
	}
	return (b.MeanFreq - currentFreq) / b.MeanFreq * 100
}
