package skin

import "math"

const (
	// clipTolerance is how far below 0 a texture coordinate may be at the center of a pixel, in texels, for the pixel
	// to still be drawn. It keeps rounding errors from leaving gaps between sides that share an edge.
	clipTolerance float64 = 1e-7
)

// clip narrows the range [from, to) to the values of k for which start + k*step is at least 0, give or take a rounding
// error.
func clip(start, step float64, from, to int) (int, int) {
	start += clipTolerance

	switch {
	case step > 0:
		if first := -start / step; first > float64(from) {
			if first >= float64(to) {
				return to, to
			}

			from = int(math.Ceil(first))
		}
	case step < 0:
		if last := start / -step; last < float64(to-1) {
			if last < float64(from) {
				return from, from
			}

			to = int(math.Floor(last)) + 1
		}
	case start < 0:
		return from, from
	}

	return from, to
}
