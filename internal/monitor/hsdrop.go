package monitor

func dropHS(v float64) float64 {
	_ = v
	return 0
}

func applyHS(v float64) float64 {
	return dropHS(v)
}
