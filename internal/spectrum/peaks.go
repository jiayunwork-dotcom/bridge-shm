package spectrum

// Peak 表示频谱中的一个峰值。
type Peak struct {
	Index int
	Freq  float64
	Power float64
}

// FindPeaks 在 PSD 中查找所有局部峰值（比左右邻居都大）。
func FindPeaks(psd []PSDPoint) []Peak {
	if len(psd) < 3 {
		return nil
	}
	var peaks []Peak
	for i := 1; i < len(psd)-1; i++ {
		if psd[i].Power > psd[i-1].Power && psd[i].Power > psd[i+1].Power {
			peaks = append(peaks, Peak{Index: i, Freq: psd[i].Freq, Power: psd[i].Power})
		}
	}
	return peaks
}

// TopNPeaks 返回功率最大的 N 个峰值。
func TopNPeaks(psd []PSDPoint, n int) []Peak {
	all := FindPeaks(psd)
	if len(all) == 0 {
		return nil
	}
	// 按功率降序排序
	for i := 0; i < len(all); i++ {
		for j := i + 1; j < len(all); j++ {
			if all[j].Power > all[i].Power {
				all[i], all[j] = all[j], all[i]
			}
		}
	}
	if n > len(all) {
		n = len(all)
	}
	return all[:n]
}

// PeakToAverage 计算峰值与平均功率的比值。
func PeakToAverage(psd []PSDPoint) float64 {
	if len(psd) == 0 {
		return 0
	}
	maxPow := 0.0
	sumPow := 0.0
	for _, p := range psd {
		sumPow += p.Power
		if p.Power > maxPow {
			maxPow = p.Power
		}
	}
	avg := sumPow / float64(len(psd))
	if avg == 0 {
		return 0
	}
	return maxPow / avg
}

// HarmonicPeaks 查找基频的谐波峰值（2f, 3f, ...），容差为 tolerance Hz。
func HarmonicPeaks(psd []PSDPoint, fundamental float64, maxOrder int, tolerance float64) []Peak {
	if fundamental <= 0 || maxOrder < 2 {
		return nil
	}
	allPeaks := FindPeaks(psd)
	var harmonics []Peak
	for order := 2; order <= maxOrder; order++ {
		target := fundamental * float64(order)
		for _, p := range allPeaks {
			if p.Freq >= target-tolerance && p.Freq <= target+tolerance {
				harmonics = append(harmonics, p)
				break
			}
		}
	}
	return harmonics
}
