package skin

// layer is the layer of the skin a side of the player model belongs to.
type layer uint8

const (
	// baseLayer is the opaque base layer of the skin
	baseLayer layer = iota
	// overlayLayer is the outside of the overlay, whose translucent pixels blend with what is behind them
	overlayLayer
	// insideLayer is the inside of the overlay floating above the base layer, seen through its transparent pixels
	insideLayer
)
