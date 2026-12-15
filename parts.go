package skin

// Parts is a set of parts of the player model.
type Parts uint8

const (
	// Head is the head of the player model, whose overlay is the hat.
	Head Parts = 1 << iota
	// Torso is the torso of the player model, whose overlay is the jacket.
	Torso
	// RightArm is the right arm of the player model, whose overlay is the right sleeve.
	RightArm
	// LeftArm is the left arm of the player model, whose overlay is the left sleeve.
	LeftArm
	// RightLeg is the right leg of the player model, whose overlay is the right pants leg.
	RightLeg
	// LeftLeg is the left leg of the player model, whose overlay is the left pants leg.
	LeftLeg
	// AllParts is every part of the player model.
	AllParts Parts = Head | Torso | RightArm | LeftArm | RightLeg | LeftLeg
)

const (
	// partCount is the number of parts of the player model, each of which is one bit of Parts, in the order above
	partCount int = 6
)
