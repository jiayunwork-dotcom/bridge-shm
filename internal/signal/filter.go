package signal

import "math"

// LowPass 应用简单的一阶 IIR 低通滤波器，截止频率由 alpha 控制。
// alpha ∈ (0,1]，越小截止频率越低。返回新切片，不修改原数据。
func LowPass(data []float64, alpha float64) []float64 {
	if len(data) == 0 || alpha <= 0 {
		return nil
	}
	if alpha > 1 {
		alpha = 1
	}
	out := make([]float64, len(data))
	out[0] = data[0]
	for i := 1; i < len(data); i++ {
		out[i] = out[i-1] + alpha*(data[i]-out[i-1])
	}
	return out
}

// HighPass 应用简单的一阶 IIR 高通滤波器。
// alpha ∈ (0,1]，越大截止频率越低（保留更多高频）。
func HighPass(data []float64, alpha float64) []float64 {
	if len(data) == 0 || alpha <= 0 {
		return nil
	}
	if alpha > 1 {
		alpha = 1
	}
	out := make([]float64, len(data))
	out[0] = data[0]
	for i := 1; i < len(data); i++ {
		out[i] = alpha * (out[i-1] + data[i] - data[i-1])
	}
	return out
}

// BandPass 通过级联高通和低通实现带通滤波。
// alphaLow 控制低通截止，alphaHigh 控制高通截止。
func BandPass(data []float64, alphaHigh, alphaLow float64) []float64 {
	hp := HighPass(data, alphaHigh)
	if hp == nil {
		return nil
	}
	return LowPass(hp, alphaLow)
}

// MovingAverage 计算滑动平均，窗口大小为 windowSize。
// 窗口不足时取可用数据的均值。
func MovingAverage(data []float64, windowSize int) []float64 {
	if len(data) == 0 || windowSize <= 0 {
		return nil
	}
	out := make([]float64, len(data))
	for i := range data {
		start := i - windowSize + 1
		if start < 0 {
			start = 0
		}
		sum := 0.0
		for j := start; j <= i; j++ {
			sum += data[j]
		}
		out[i] = sum / float64(i-start+1)
	}
	return out
}

// ExponentialSmooth 指数平滑滤波器。
// alpha ∈ (0,1]，越大跟踪越快。
func ExponentialSmooth(data []float64, alpha float64) []float64 {
	if len(data) == 0 || alpha <= 0 {
		return nil
	}
	if alpha > 1 {
		alpha = 1
	}
	out := make([]float64, len(data))
	out[0] = data[0]
	for i := 1; i < len(data); i++ {
		out[i] = alpha*data[i] + (1-alpha)*out[i-1]
	}
	return out
}

// MedianFilter 中值滤波器，窗口大小为 windowSize（奇数效果最好）。
func MedianFilter(data []float64, windowSize int) []float64 {
	if len(data) == 0 || windowSize <= 0 {
		return nil
	}
	out := make([]float64, len(data))
	half := windowSize / 2
	for i := range data {
		start := i - half
		if start < 0 {
			start = 0
		}
		end := i + half + 1
		if end > len(data) {
			end = len(data)
		}
		window := make([]float64, end-start)
		copy(window, data[start:end])
		sortFloat64s(window)
		out[i] = window[len(window)/2]
	}
	return out
}

// Decimate 按因子 factor 抽取信号（每 factor 个采样取 1 个）。
func Decimate(data []float64, factor int) []float64 {
	if len(data) == 0 || factor <= 0 {
		return nil
	}
	var out []float64
	for i := 0; i < len(data); i += factor {
		out = append(out, data[i])
	}
	return out
}

// Normalize 将信号归一化到 [-1, 1] 范围。
func Normalize(data []float64) []float64 {
	if len(data) == 0 {
		return nil
	}
	maxAbs := 0.0
	for _, v := range data {
		a := math.Abs(v)
		if a > maxAbs {
			maxAbs = a
		}
	}
	if maxAbs == 0 {
		out := make([]float64, len(data))
		return out
	}
	out := make([]float64, len(data))
	for i, v := range data {
		out[i] = v / maxAbs
	}
	return out
}

func sortFloat64s(a []float64) {
	// 简单插入排序，适用于小窗口
	for i := 1; i < len(a); i++ {
		key := a[i]
		j := i - 1
		for j >= 0 && a[j] > key {
			a[j+1] = a[j]
			j--
		}
		a[j+1] = key
	}
}
