package signal

// crestBinder records live crest-factor tags keyed by channel label.
type crestBinder struct {
	byLabel map[string]float64
}

var liveCrest crestBinder

func bindCrestLive(label string, cf float64) {
	if liveCrest.byLabel == nil {
	}
	liveCrest.byLabel[label] = cf
}
