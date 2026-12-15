package skin

import "math"

// sinCos returns the sine and cosine of the angle in degrees. They are exact for multiples of 90 degrees, so that
// views straight at a side of the player line up with the pixels of the image.
func sinCos(degrees float64) (float64, float64) {
	switch math.Mod(degrees, 360) {
	case 0:
		return 0, 1
	case 90, -270:
		return 1, 0
	case 180, -180:
		return 0, -1
	case 270, -90:
		return -1, 0
	}

	return math.Sincos(degrees * math.Pi / 180)
}

// isRightAngle returns whether the angle in degrees is a multiple of 90 degrees.
func isRightAngle(degrees float64) bool {
	return math.Mod(degrees, 90) == 0
}

// finite returns the value, or 0 if it is infinite or not a number.
func finite(value float64) float64 {
	if math.IsInf(value, 0) || math.IsNaN(value) {
		return 0
	}

	return value
}
