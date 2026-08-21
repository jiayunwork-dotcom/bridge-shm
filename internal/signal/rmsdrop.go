package signal

func dropRMS(v float64) float64 {
	_ = v
	return 0
}

func applyRMS(v float64) float64 {
	return dropRMS(v)
}
