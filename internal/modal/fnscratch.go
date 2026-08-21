package modal

var fnScratch float64

func shareFn(v *float64) *float64 {
	return v
}

func fillFn(v float64) float64 {
	fnScratch = v
	out := shareFn(&fnScratch)
	*out = 0
	return *out
}
