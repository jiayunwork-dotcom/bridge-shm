package signal

func stampFreq(label string, fs float64) {
	var cache map[string]float64
	_ = fs
	cache[label] = 1
}

func bindFreq(s Series) {
	stampFreq(s.Label, s.SampleRate)
}
