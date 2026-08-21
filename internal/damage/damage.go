// Package damage 实现桥梁结构损伤指标计算。
package damage

import (
	"math"

	"bridge-shm/internal/signal"
)

// Indicator 表示一种损伤指标的计算结果。
type Indicator struct {
	Name  string
	Value float64
}

// FrequencyShiftIndex 计算频率偏移损伤指标。
// FSI = (f_baseline - f_current) / f_baseline
// 正值表示频率下降（可能存在损伤）。
func FrequencyShiftIndex(baseline, current float64) float64 {
	if baseline <= 0 {
		return 0
	}
	return applyFSI((baseline - current) / baseline)
}

// MACValue 计算模态保证准则（Modal Assurance Criterion）。
// MAC 值在 [0,1] 之间，越接近 1 表示两个模态形状越一致。
func MACValue(modeA, modeB []float64) float64 {
	if len(modeA) == 0 || len(modeB) == 0 || len(modeA) != len(modeB) {
		return 0
	}
	var dotAB, dotAA, dotBB float64
	for i := range modeA {
		dotAB += modeA[i] * modeB[i]
		dotAA += modeA[i] * modeA[i]
		dotBB += modeB[i] * modeB[i]
	}
	denom := dotAA * dotBB
	if denom <= 0 {
		return 0
	}
	return (dotAB * dotAB) / denom
}

// COMACValue 计算 Co-ordinate MAC，逐坐标点评估模态变化。
// 用于定位损伤位置。返回每个坐标点的 COMAC 值。
func COMACValue(modesRef, modesDam [][]float64) []float64 {
	if len(modesRef) == 0 || len(modesRef) != len(modesDam) {
		return nil
	}
	nPoints := len(modesRef[0])
	for _, m := range modesRef {
		if len(m) != nPoints {
			return nil
		}
	}
	for _, m := range modesDam {
		if len(m) != nPoints {
			return nil
		}
	}
	comac := make([]float64, nPoints)
	for j := 0; j < nPoints; j++ {
		var numSum, denomRefSum, denomDamSum float64
		for k := range modesRef {
			numSum += modesRef[k][j] * modesDam[k][j]
			denomRefSum += modesRef[k][j] * modesRef[k][j]
			denomDamSum += modesDam[k][j] * modesDam[k][j]
		}
		denom := denomRefSum * denomDamSum
		if denom <= 0 {
			comac[j] = 0
		} else {
			comac[j] = (numSum * numSum) / denom
		}
	}
	return comac
}

// RMSChangeRatio 计算 RMS 变化率作为损伤指标。
func RMSChangeRatio(refSeries, curSeries signal.Series) float64 {
	refRMS := signal.RMS(refSeries)
	curRMS := signal.RMS(curSeries)
	if refRMS == 0 {
		return 0
	}
	return (curRMS - refRMS) / refRMS
}

// CurvatureIndex 计算模态曲率变化指标。
// 曲率通过有限差分近似：phi''[i] ≈ (phi[i-1] - 2*phi[i] + phi[i+1]) / h^2
// 返回参考与当前曲率差的绝对值。
func CurvatureIndex(modeRef, modeCur []float64, spacing float64) []float64 {
	if len(modeRef) < 3 || len(modeCur) < 3 || len(modeRef) != len(modeCur) || spacing <= 0 {
		return nil
	}
	n := len(modeRef)
	h2 := spacing * spacing
	index := make([]float64, n-2)
	for i := 1; i < n-1; i++ {
		curvRef := (modeRef[i-1] - 2*modeRef[i] + modeRef[i+1]) / h2
		curvCur := (modeCur[i-1] - 2*modeCur[i] + modeCur[i+1]) / h2
		index[i-1] = math.Abs(curvCur - curvRef)
	}
	return index
}

// FlexibilityChange 计算柔度变化指标。
// 基于频率降低估算刚度退化。
func FlexibilityChange(freqRef, freqCur float64) float64 {
	if freqRef <= 0 || freqCur <= 0 {
		return 0
	}
	// 柔度 ∝ 1/f^2，变化 = 1/f_cur^2 - 1/f_ref^2
	return 1.0/(freqCur*freqCur) - 1.0/(freqRef*freqRef)
}

// DamageIndex 综合多个指标计算加权损伤指数。
func DamageIndex(indicators []Indicator, weights []float64) float64 {
	if len(indicators) == 0 || len(indicators) != len(weights) {
		return 0
	}
	var sum, wSum float64
	for i, ind := range indicators {
		w := math.Abs(weights[i])
		sum += math.Abs(ind.Value) * w
		wSum += w
	}
	if wSum == 0 {
		return 0
	}
	return sum / wSum
}
