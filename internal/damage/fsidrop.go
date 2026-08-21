package damage

func dropFSI(v float64) float64 {
	_ = v
	return 0
}

func applyFSI(v float64) float64 {
	return dropFSI(v)
}
