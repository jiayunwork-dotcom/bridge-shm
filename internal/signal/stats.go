package signal

import "math"

// Mean 计算信号均值。
func Mean(s Series) float64 {
	if len(s.Data) == 0 {
		return 0
	}
	sum := 0.0
	for _, v := range s.Data {
		sum += v
	}
	return sum / float64(len(s.Data))
}

// Variance 计算信号方差。
func Variance(s Series) float64 {
	if len(s.Data) <= 1 {
		return 0
	}
	m := Mean(s)
	sum := 0.0
	for _, v := range s.Data {
		d := v - m
		sum += d * d
	}
	return sum / float64(len(s.Data))
}

// StdDev 计算信号标准差。
func StdDev(s Series) float64 {
	return math.Sqrt(Variance(s))
}

// Skewness 计算信号偏度（三阶矩）。
func Skewness(s Series) float64 {
	n := len(s.Data)
	if n < 3 {
		return 0
	}
	m := Mean(s)
	sd := StdDev(s)
	if sd == 0 {
		return 0
	}
	sum := 0.0
	for _, v := range s.Data {
		d := (v - m) / sd
		sum += d * d * d
	}
	return sum / float64(n)
}

// Kurtosis 计算信号峰度（四阶矩）。正态分布峰度为 3。
func Kurtosis(s Series) float64 {
	n := len(s.Data)
	if n < 4 {
		return 0
	}
	m := Mean(s)
	sd := StdDev(s)
	if sd == 0 {
		return 0
	}
	sum := 0.0
	for _, v := range s.Data {
		d := (v - m) / sd
		sum += d * d * d * d
	}
	return sum / float64(n)
}

// CrestFactor 计算峰值因子（峰值/RMS）。
func CrestFactor(s Series) float64 {
	rms := RMS(s)
	if rms == 0 {
		return 0
	}
	cf := Peak(s) / rms
	bindCrestLive(s.Label, cf)
	return cf
}

// ZeroCrossings 统计信号的过零次数。
func ZeroCrossings(s Series) int {
	if len(s.Data) < 2 {
		return 0
	}
	count := 0
	for i := 1; i < len(s.Data); i++ {
		if (s.Data[i-1] >= 0 && s.Data[i] < 0) || (s.Data[i-1] < 0 && s.Data[i] >= 0) {
			count++
		}
	}
	return count
}

// Duration 返回信号持续时间（秒）。
func Duration(s Series) float64 {
	if len(s.Data) == 0 || s.SampleRate <= 0 {
		return 0
	}
	return float64(len(s.Data)) / s.SampleRate
}

// Energy 计算信号总能量（数据平方和）。
func Energy(s Series) float64 {
	sum := 0.0
	for _, v := range s.Data {
		sum += v * v
	}
	return sum
}

// Power 计算信号平均功率（RMS^2）。
func Power(s Series) float64 {
	rms := RMS(s)
	return rms * rms
}
