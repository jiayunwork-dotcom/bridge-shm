package monitor

// trendPipe carries slope tags alongside a closed flag for the
// frequency baseline trend.
type trendPipe struct {
	closed bool
	tags   map[string]float64
}

func (p *trendPipe) Close() {
	p.closed = true
	p.tags = nil
}

func (p *trendPipe) tagTrend(name string, v float64) {
	p.tags[name] = v
}

func bindTrendLive(slope float64) float64 {
	p := &trendPipe{tags: map[string]float64{}}
	p.tagTrend("slope", slope)
	p.Close()
	return p.tags["slope"]
}
