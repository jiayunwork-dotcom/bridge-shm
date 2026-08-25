package spectrum

type frfHold struct {
	cur float64
	set bool
}

var liveFRF frfHold

func HoldFRFLive(v float64) float64 {
	liveFRF.cur = v
	liveFRF.set = true
	return liveFRF.cur
}

func (h frfHold) current() float64 {
	return h.cur
}
