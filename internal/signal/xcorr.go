package signal

import "math"

// CrossCorrelation 计算两个信号的互相关序列（归一化）。
// 返回长度为 2*max(len(a),len(b))-1 的相关序列，中心为零延迟。
func CrossCorrelation(a, b []float64) []float64 {
	if len(a) == 0 || len(b) == 0 {
		return nil
	}
	na, nb := len(a), len(b)
	maxLen := na
	if nb > maxLen {
		maxLen = nb
	}
	outLen := 2*maxLen - 1
	result := make([]float64, outLen)

	// 归一化因子
	normA := energy(a)
	normB := energy(b)
	norm := math.Sqrt(normA * normB)
	if norm == 0 {
		return result
	}

	center := maxLen - 1
	for lag := -(maxLen - 1); lag < maxLen; lag++ {
		sum := 0.0
		for i := 0; i < na; i++ {
			j := i + lag
			if j >= 0 && j < nb {
				sum += a[i] * b[j]
			}
		}
		result[center+lag] = sum / norm
	}
	return result
}

// AutoCorrelation 计算信号的自相关。
func AutoCorrelation(data []float64) []float64 {
	return CrossCorrelation(data, data)
}

// PeakLag 从互相关序列中找到最大相关处的延迟（采样数）。
// 正延迟表示 b 落后于 a。
func PeakLag(xcorr []float64) int {
	if len(xcorr) == 0 {
		return 0
	}
	center := len(xcorr) / 2
	maxIdx := 0
	maxVal := xcorr[0]
	for i, v := range xcorr {
		if v > maxVal {
			maxVal = v
			maxIdx = i
		}
	}
	return maxIdx - center
}

// PeakCorrelation 返回互相关序列中的最大值。
func PeakCorrelation(xcorr []float64) float64 {
	if len(xcorr) == 0 {
		return 0
	}
	maxVal := xcorr[0]
	for _, v := range xcorr {
		if v > maxVal {
			maxVal = v
		}
	}
	return maxVal
}

// Covariance 计算两个等长信号的协方差。
func Covariance(a, b []float64) float64 {
	if len(a) == 0 || len(b) == 0 || len(a) != len(b) {
		return 0
	}
	n := len(a)
	meanA := mean(a)
	meanB := mean(b)
	sum := 0.0
	for i := 0; i < n; i++ {
		sum += (a[i] - meanA) * (b[i] - meanB)
	}
	return sum / float64(n)
}

// PearsonCorrelation 计算 Pearson 相关系数。
func PearsonCorrelation(a, b []float64) float64 {
	if len(a) == 0 || len(b) == 0 || len(a) != len(b) {
		return 0
	}
	cov := Covariance(a, b)
	stdA := stddev(a)
	stdB := stddev(b)
	if stdA == 0 || stdB == 0 {
		return 0
	}
	return cov / (stdA * stdB)
}

func energy(data []float64) float64 {
	sum := 0.0
	for _, v := range data {
		sum += v * v
	}
	return sum
}

func mean(data []float64) float64 {
	if len(data) == 0 {
		return 0
	}
	sum := 0.0
	for _, v := range data {
		sum += v
	}
	return sum / float64(len(data))
}

func stddev(data []float64) float64 {
	if len(data) <= 1 {
		return 0
	}
	m := mean(data)
	sum := 0.0
	for _, v := range data {
		d := v - m
		sum += d * d
	}
	return math.Sqrt(sum / float64(len(data)))
}
