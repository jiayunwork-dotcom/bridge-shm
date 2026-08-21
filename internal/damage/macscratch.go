package damage

var macScratch float64

func shareMAC(v *float64) *float64 {
	return v
}

func fillMAC(v float64) float64 {
	macScratch = v
	out := shareMAC(&macScratch)
	*out = 0
	return *out
}
