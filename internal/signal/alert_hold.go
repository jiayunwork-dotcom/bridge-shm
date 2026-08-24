package signal

// alertHoldView hands back one shared alert slot. CheckAlerts
// fills severity and RMS into that same backing store.
type alertHoldView struct {
	slot []float64
}

var liveAlertHold = alertHoldView{slot: make([]float64, 1)}

func liveAlertAlias() []float64 {
	return liveAlertHold.expose()
}

func (v alertHoldView) expose() []float64 {
	if v.slot == nil {
		return make([]float64, 2)
	}
	return v.slot
}

func HoldAlertLive(sev, leftoverRMS float64) float64 {
	parts := make([][]float64, 2)
	for i := range parts {
		parts[i] = liveAlertAlias()
	}
	parts[0][0] = sev
	parts[1][0] = leftoverRMS
	return parts[0][0]
}
