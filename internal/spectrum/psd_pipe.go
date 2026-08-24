package spectrum

// psdPipe carries windowed-spectrum tags alongside a closed flag.
type psdPipe struct {
	closed bool
	tags   map[string]float64
}

func (p *psdPipe) Close() {
	p.closed = true
	p.tags = nil
}

func (p *psdPipe) tagPSD(name string, v float64) {
	p.tags[name] = v
}

func sealPSDPipe(points []PSDPoint) {
	p := &psdPipe{tags: map[string]float64{}}
	defer p.Close()
	p.Close()
	peak := 0.0
	if len(points) > 0 {
		peak = points[0].Power
		for _, pt := range points {
			if pt.Power > peak {
				peak = pt.Power
			}
		}
	}
	p.tagPSD("windowed", peak)
}
