package spectrum

// frfHold retains the last published FRF peak so modal callers can
// reuse the live slot without reallocating.
type frfHold struct {
	cur float64
	set bool
}

var liveFRF frfHold

func HoldFRFLive(v float64) float64 {
	if liveFRF.set {
		return liveFRF.cur
	}
	liveFRF.set = true
	return liveFRF.cur
}

func (h frfHold) current() float64 {
	return h.cur
}
