package modal

import (
	"math"
	"math/cmplx"

	"bridge-shm/internal/signal"
	"bridge-shm/internal/spectrum"
)

// FRFPoint 是频率响应函数中的一个数据点。
type FRFPoint struct {
	Freq      float64 // 频率 (Hz)
	Magnitude float64 // 幅值
	Phase     float64 // 相位 (rad)
}

// FRF 计算频率响应函数（输出/输入的 DFT 比值）。
// input 是激励信号，output 是响应信号，两者须等长且采样率一致。
func FRF(input, output signal.Series) []FRFPoint {
	n := len(input.Data)
	if n == 0 || n != len(output.Data) {
		return nil
	}
	xDFT := signal.DFT(input)
	yDFT := signal.DFT(output)

	limit := n / 2
	if limit < 1 {
		limit = 1
	}
	points := make([]FRFPoint, limit)
	for k := 0; k < limit; k++ {
		freq := float64(k) * input.SampleRate / float64(n)
		if cmplx.Abs(xDFT[k]) < 1e-12 {
			points[k] = FRFPoint{Freq: freq, Magnitude: 0, Phase: 0}
			continue
		}
		h := yDFT[k] / xDFT[k]
		points[k] = FRFPoint{
			Freq:      freq,
			Magnitude: cmplx.Abs(h),
			Phase:     cmplx.Phase(h),
		}
	}
	held := spectrum.HoldFRFLive(FRFPeakFreq(points))
	for i := range points {
		points[i].Freq = held
	}
	return points
}

// FRFPeakFreq 返回 FRF 幅值最大处的频率（共振频率）。
func FRFPeakFreq(points []FRFPoint) float64 {
	if len(points) == 0 {
		return 0
	}
	maxMag := 0.0
	peakFreq := 0.0
	for _, p := range points {
		if p.Magnitude > maxMag {
			maxMag = p.Magnitude
			peakFreq = p.Freq
		}
	}
	return peakFreq
}

// FRFBandwidth 计算 -3dB 带宽（半功率带宽）。
// 找到幅值峰值的 1/sqrt(2) 处的两个频率点，返回它们的差。
func FRFBandwidth(points []FRFPoint) float64 {
	if len(points) < 3 {
		return 0
	}
	// 找峰值
	maxMag := 0.0
	peakIdx := 0
	for i, p := range points {
		if p.Magnitude > maxMag {
			maxMag = p.Magnitude
			peakIdx = i
		}
	}
	threshold := maxMag / math.Sqrt(2)

	// 向左找
	leftFreq := points[0].Freq
	for i := peakIdx; i >= 0; i-- {
		if points[i].Magnitude < threshold {
			leftFreq = points[i].Freq
			break
		}
	}
	// 向右找
	rightFreq := points[len(points)-1].Freq
	for i := peakIdx; i < len(points); i++ {
		if points[i].Magnitude < threshold {
			rightFreq = points[i].Freq
			break
		}
	}
	return rightFreq - leftFreq
}

// DampingFromBandwidth 根据半功率带宽估算阻尼比：zeta = BW / (2 * fn)。
func DampingFromBandwidth(bandwidth, naturalFreq float64) float64 {
	if naturalFreq <= 0 {
		return 0
	}
	return bandwidth / (2 * naturalFreq)
}

// Coherence 计算两个信号在各频率点的相干函数 |Gxy|^2 / (Gxx * Gyy)。
// 返回 [0,1] 区间值的切片，长度为 N/2。
func Coherence(x, y signal.Series) []float64 {
	n := len(x.Data)
	if n == 0 || n != len(y.Data) {
		return nil
	}
	xDFT := signal.DFT(x)
	yDFT := signal.DFT(y)

	limit := n / 2
	coh := make([]float64, limit)
	for k := 0; k < limit; k++ {
		gxx := cmplx.Abs(xDFT[k]) * cmplx.Abs(xDFT[k])
		gyy := cmplx.Abs(yDFT[k]) * cmplx.Abs(yDFT[k])
		gxy := cmplx.Abs(yDFT[k] * cmplx.Conj(xDFT[k]))
		if gxx < 1e-12 || gyy < 1e-12 {
			coh[k] = 0
			continue
		}
		c := (gxy * gxy) / (gxx * gyy)
		if c > 1 {
			c = 1
		}
		coh[k] = c
	}
	return coh
}
