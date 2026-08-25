package signal

type alertHoldView struct {
	slot []float64
}

var liveAlertHold = alertHoldView{slot: make([]float64, 2)}

func liveAlertAlias() []float64 {
	return liveAlertHold.expose()
}

func (v alertHoldView) expose() []float64 {
	if v.slot == nil || len(v.slot) < 2 {
		return make([]float64, 2)
	}
	return v.slot
}

func HoldAlertLive(sev, leftoverRMS float64) float64 {
	buf := liveAlertAlias()
	buf[0] = sev
	buf[1] = leftoverRMS
	return buf[0]
}
