package skin

import "math"

// brightness returns how bright a side facing the direction is drawn, out of 256. The shading, from 0 to 1, darkens
// it from full brightness up to the shading the game gives blocks, lit from above: full brightness on top, 80% on the
// front and back, 60% on the sides and 50% underneath, mixed for the directions in between.
func brightness(normal vector, shading float64) uint32 {
	if shading == 0 {
		return fullBrightness
	}

	var (
		n     vector  = normal.Scale(1 / normal.Length())
		light float64 = 0.6*n.X*n.X + 0.8*n.Z*n.Z
	)

	if n.Y > 0 {
		light += n.Y * n.Y
	} else {
		light += 0.5 * n.Y * n.Y
	}

	return uint32(math.Round((1 - shading*(1-light)) * float64(fullBrightness)))
}
