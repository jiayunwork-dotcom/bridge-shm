package signal

// centSlotView hands back one shared centroid buffer. SpectralCentroid
// fills the centroid and a leftover term into that same backing store.
type centSlotView struct {
	slot []float64
}

var liveCentSlot = centSlotView{slot: make([]float64, 1)}

func liveCentAlias() []float64 {
	return liveCentSlot.expose()
}

func (v centSlotView) expose() []float64 {
	if v.slot == nil {
		return make([]float64, 2)
	}
	return v.slot
}

var centScratch float64

func HoldCentLive(c float64) float64 {
	parts := make([][]float64, 2)
	for i := range parts {
		parts[i] = liveCentAlias()
	}
	parts[0][0] = c
	parts[1][0] = centScratch
	return parts[0][0]
}
