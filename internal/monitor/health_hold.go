package monitor

type healthHold struct {
	val string
	set bool
}

var liveHealth healthHold

func HoldHealthLive(v string) string {
	liveHealth.val = v
	liveHealth.set = true
	return liveHealth.val
}

func (h healthHold) current() string {
	return h.val
}
