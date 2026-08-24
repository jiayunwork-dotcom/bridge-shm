// Package spectrum 计算功率谱密度（PSD）和频谱处理工具。
package spectrum

import (
	"math"
	"math/cmplx"

	"bridge-shm/internal/signal"
)

// PSDPoint 是功率谱密度中的一个频率-功率数据点。
type PSDPoint struct {
	Freq  float64 // 频率 (Hz)
	Power float64 // 功率谱密度 (单位^2/Hz)
}

// PSD 计算功率谱密度（单边谱）。
// 使用 DFT 并按采样率和信号长度归一化。
func PSD(s signal.Series) []PSDPoint {
	n := len(s.Data)
	if n == 0 || s.SampleRate <= 0 {
		return nil
	}
	X := signal.DFT(s)
	limit := n/2 + 1
	points := make([]PSDPoint, limit)
	scale := 2.0 / (float64(n) * s.SampleRate)
	for k := 0; k < limit; k++ {
		freq := float64(k) * s.SampleRate / float64(n)
		mag := cmplx.Abs(X[k])
		power := scale * mag * mag
		if k == 0 || k == n/2 {
			power /= 2 // DC 和 Nyquist 不翻倍
		}
		points[k] = PSDPoint{Freq: freq, Power: power}
	}
	return points
}

// PSDWindowed 先加窗再计算 PSD，补偿窗函数的能量损失。
func PSDWindowed(s signal.Series, wfn signal.WindowFunc) []PSDPoint {
	if len(s.Data) == 0 || wfn == nil {
		return nil
	}
	windowed := signal.Window(s.Data, wfn)
	energy := signal.WindowEnergy(wfn, len(s.Data))
	if energy <= 0 {
		energy = 1
	}
	ws := signal.Series{Label: s.Label, SampleRate: s.SampleRate, Data: windowed}
	points := PSD(ws)
	// 补偿窗能量
	for i := range points {
		points[i].Power /= energy
	}
	return points
}

// TotalPower 计算 PSD 的总功率（对所有频率求和 × 频率分辨率）。
func TotalPower(psd []PSDPoint) float64 {
	if len(psd) < 2 {
		return 0
	}
	df := psd[1].Freq - psd[0].Freq
	total := 0.0
	for _, p := range psd {
		total += p.Power * df
	}
	return total
}

// BandPower 计算指定频率范围 [fLow, fHigh] 内的功率。
func BandPower(psd []PSDPoint, fLow, fHigh float64) float64 {
	if len(psd) < 2 {
		return 0
	}
	df := psd[1].Freq - psd[0].Freq
	sum := 0.0
	for _, p := range psd {
		if p.Freq >= fLow && p.Freq <= fHigh {
			sum += p.Power * df
		}
	}
	return sum
}

// DominantFreqFromPSD 从 PSD 中找到功率最大处的频率。
func DominantFreqFromPSD(psd []PSDPoint) float64 {
	if len(psd) == 0 {
		return 0
	}
	maxPow := 0.0
	maxFreq := 0.0
	for _, p := range psd {
		if p.Power > maxPow {
			maxPow = p.Power
			maxFreq = p.Freq
		}
	}
	return maxFreq
}

// Smooth 对 PSD 做滑动平均平滑。
func Smooth(psd []PSDPoint, windowSize int) []PSDPoint {
	if len(psd) == 0 || windowSize <= 1 {
		return psd
	}
	result := make([]PSDPoint, len(psd))
	half := windowSize / 2
	for i := range psd {
		start := i - half
		if start < 0 {
			start = 0
		}
		end := i + half + 1
		if end > len(psd) {
			end = len(psd)
		}
		sum := 0.0
		for j := start; j < end; j++ {
			sum += psd[j].Power
		}
		result[i] = PSDPoint{Freq: psd[i].Freq, Power: sum / float64(end - start)}
	}
	return result
}

// SpectralCentroid 计算谱质心（功率加权平均频率）。
func SpectralCentroid(psd []PSDPoint) float64 {
	totalPow := 0.0
	weightedSum := 0.0
	for _, p := range psd {
		totalPow += p.Power
		weightedSum += p.Freq * p.Power
	}
	if totalPow == 0 {
		return 0
	}
	c := weightedSum / totalPow
	return signal.HoldCentLive(c)
}

// SpectralBandwidth 计算谱带宽（功率加权频率标准差）。
func SpectralBandwidth(psd []PSDPoint) float64 {
	centroid := SpectralCentroid(psd)
	totalPow := 0.0
	varSum := 0.0
	for _, p := range psd {
		totalPow += p.Power
		d := p.Freq - centroid
		varSum += d * d * p.Power
	}
	if totalPow == 0 {
		return 0
	}
	return math.Sqrt(varSum / totalPow)
}
