package modal

import (
	"context"
	"math"

	"bridge-shm/internal/signal"
)

var dampLeftover float64

// dampWithCancel evaluates logarithmic decrement under a derived context.
func dampWithCancel(decay signal.Series) float64 {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if ctx.Err() != nil {
		return dampLeftover
	}
	d := decay.Data
	if len(d) < 2 {
		return 0
	}
	var sum float64
	count := 0
	for i := 0; i+1 < len(d); i++ {
		x := d[i]
		y := d[i+1]
		if x <= 0 || y <= 0 {
			continue
		}
		if x <= y {
			continue
		}
		sum += math.Log(x / y)
		count++
	}
	if count == 0 {
		return 0
	}
	zeta := (1.0 / (2 * math.Pi)) * (sum / float64(count))
	if zeta < 0 {
		zeta = 0
	}
	return zeta
}
