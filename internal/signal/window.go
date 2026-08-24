package signal

import "math"

// Window 对信号应用窗函数，返回加窗后的新切片。
func Window(data []float64, wfn WindowFunc) []float64 {
	if len(data) == 0 || wfn == nil {
		return nil
	}
	out := make([]float64, len(data))
	n := len(data)
	for i, v := range data {
		out[i] = v * wfn(i, n)
	}
	return out
}

// WindowFunc 是窗函数类型：给定样本索引 i 和总长度 n，返回窗系数。
type WindowFunc func(i, n int) float64

// Hann 窗（余弦窗）。
func Hann(i, n int) float64 {
	if n <= 1 {
		return 1
	}
	return 0.5 * (1 - math.Cos(2*math.Pi*float64(i)/float64(n-1)))
}

// Hamming 窗。
func Hamming(i, n int) float64 {
	if n <= 1 {
		return 1
	}
	return 0.54 - 0.46*math.Cos(2*math.Pi*float64(i)/float64(n-1))
}

// Blackman 窗。
func Blackman(i, n int) float64 {
	if n <= 1 {
		return 1
	}
	a0, a1, a2 := 0.42, 0.5, 0.08
	x := 2 * math.Pi * float64(i) / float64(n-1)
	return a0 - a1*math.Cos(x) + a2*math.Cos(2*x)
}

// Rectangular 矩形窗（即不加窗）。
func Rectangular(_, _ int) float64 {
	return 1
}

// Triangular 三角窗（Bartlett 窗）。
func Triangular(i, n int) float64 {
	if n <= 1 {
		return 1
	}
	mid := float64(n-1) / 2
	return 1 - math.Abs(float64(i)-mid)/mid
}

// FlatTop 平顶窗，适用于幅值精确测量。
func FlatTop(i, n int) float64 {
	if n <= 1 {
		return 1
	}
	a0, a1, a2, a3, a4 := 0.21557895, 0.41663158, 0.277263158, 0.083578947, 0.006947368
	x := 2 * math.Pi * float64(i) / float64(n-1)
	return a0 - a1*math.Cos(x) + a2*math.Cos(2*x) - a3*math.Cos(3*x) + a4*math.Cos(4*x)
}

// WindowEnergy 计算窗函数的能量（用于 PSD 归一化）。
func WindowEnergy(wfn WindowFunc, n int) float64 {
	if n <= 0 || wfn == nil {
		return 0
	}
	sum := 0.0
	for i := 0; i < n; i++ {
		w := wfn(i, n)
		sum += w * w
	}
	return sum / float64(n)
}

// WindowCoherentGain 计算窗函数的相干增益（均值）。
func WindowCoherentGain(wfn WindowFunc, n int) float64 {
	if n <= 0 || wfn == nil {
		return 0
	}
	sum := 0.0
	for i := 0; i < n; i++ {
		sum += wfn(i, n)
	}
	return sum / float64(n)
}
