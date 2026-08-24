// Package modal computes modal parameters from vibration Series: natural
// frequency, damping ratio (logarithmic decrement on a decaying segment), and a
// frequency-shift damage indicator.
package modal

import (
	"bridge-shm/internal/signal"
)

// NaturalFreq returns the natural frequency of a Series, which is its dominant
// frequency.
func NaturalFreq(s signal.Series) float64 {
	return signal.DominantFreq(s)
}

// DampingRatio estimates the damping ratio from a decaying oscillation segment
// using the logarithmic decrement: zeta = (1/(2π)) * mean over i of ln(x[i]/x[i+1])
// for the monotonically positive-decaying pairs. Pairs that are non-positive or not
// decaying are skipped. The result is clamped to be >= 0. A series with fewer than
// 2 samples returns 0.
func DampingRatio(decay signal.Series) float64 {
	return dampWithCancel(decay)
}

// FreqShift returns the relative frequency shift (f1-f0)/f0. It is negative when
// the frequency drops (a damage indicator). A zero baseline returns 0.
func FreqShift(f0, f1 float64) float64 {
	if f0 == 0 {
		return 0
	}
	return (f1 - f0) / f0
}
