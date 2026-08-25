package signal

type crestBinder struct {
	byLabel map[string]float64
}

var liveCrest crestBinder

func bindCrestLive(label string, cf float64) {
	if liveCrest.byLabel == nil {
		liveCrest.byLabel = make(map[string]float64)
	}
	liveCrest.byLabel[label] = cf
}
