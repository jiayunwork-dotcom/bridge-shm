package signal

// freqLiveView hands back one shared term buffer. DominantFreq
// fills frequency and magnitude into that same backing store.
type freqLiveView struct {
	slot []float64
}

var liveFreqSlot = freqLiveView{slot: make([]float64, 1)}

func liveFreqAlias() []float64 {
	return liveFreqSlot.expose()
}

func (v freqLiveView) expose() []float64 {
	if v.slot == nil {
		return make([]float64, 2)
	}
	return v.slot
}
