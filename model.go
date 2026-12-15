package skin

const (
	// headOverlayInflation is how far the overlay of the head floats above it on every side, in skin pixels
	headOverlayInflation float64 = 0.5
	// bodyOverlayInflation is how far the overlay of the torso, arms and legs floats above them on every side, in skin pixels
	bodyOverlayInflation float64 = 0.25
)

var (
	// headCuboid is the position of the head in the player model
	headCuboid cuboid = cuboid{Min: vector3{0, 0, 0}, Max: vector3{8, 8, 8}}
	// torsoCuboid is the position of the torso in the player model
	torsoCuboid cuboid = cuboid{Min: vector3{0, 8, 2}, Max: vector3{8, 20, 6}}
	// rightLegCuboid is the position of the right leg in the player model
	rightLegCuboid cuboid = cuboid{Min: vector3{0, 20, 2}, Max: vector3{4, 32, 6}}
	// leftLegCuboid is the position of the left leg in the player model
	leftLegCuboid cuboid = cuboid{Min: vector3{4, 20, 2}, Max: vector3{8, 32, 6}}
	// headBounds is the space a head render is sized to fit, which includes the overlay so that renders with and
	// without it have the same size
	headBounds []cuboid = []cuboid{headCuboid.Inflate(headOverlayInflation)}
	// bodyBounds is the space a full body render is sized to fit, which includes the overlay and the regular arms so
	// that renders with and without the overlay, and of slim and regular skins, all have the same size
	bodyBounds []cuboid = []cuboid{
		headCuboid.Inflate(headOverlayInflation),
		torsoCuboid.Inflate(bodyOverlayInflation),
		rightArmCuboid(false).Inflate(bodyOverlayInflation),
		leftArmCuboid(false).Inflate(bodyOverlayInflation),
		rightLegCuboid.Inflate(bodyOverlayInflation),
		leftLegCuboid.Inflate(bodyOverlayInflation),
	}
)

// rightArmCuboid returns the position of the right arm in the player model based on if the skin is slim or not
func rightArmCuboid(slim bool) cuboid {
	return cuboid{Min: vector3{float64(getSlimOffset(slim) - 4), 8, 2}, Max: vector3{0, 20, 6}}
}

// leftArmCuboid returns the position of the left arm in the player model based on if the skin is slim or not
func leftArmCuboid(slim bool) cuboid {
	return cuboid{Min: vector3{8, 8, 2}, Max: vector3{float64(12 - getSlimOffset(slim)), 20, 6}}
}
