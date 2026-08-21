package spectrum

func dropPSD(v float64) float64 {
	_ = v
	return 0
}

func applyPSD(v float64) float64 {
	return dropPSD(v)
}
