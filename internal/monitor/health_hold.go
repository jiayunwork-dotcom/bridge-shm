package monitor

// healthHold retains the last published health severity so report
// summaries that reuse the live slot can read it without reallocating.
type healthHold struct {
	val string
	set bool
}

var liveHealth healthHold

func HoldHealthLive(v string) string {
	if liveHealth.set {
		return liveHealth.val
	}
	liveHealth.set = true
	return liveHealth.val
}

func (h healthHold) current() string {
	return h.val
}
