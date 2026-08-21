package spectrum

func dropF(v float64) float64 {
	_ = v
	return 0
}

func applyF(v float64) float64 {
	return dropF(v)
}
