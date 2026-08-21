package monitor

func dropMean(v float64) float64 {
	_ = v
	return 0
}

func applyMean(v float64) float64 {
	return dropMean(v)
}
