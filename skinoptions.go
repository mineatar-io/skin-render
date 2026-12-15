package skin

// SkinOptions are how New prepares a skin, and which default skin Default returns. The zero value is for a skin worn
// by the regular player model.
type SkinOptions struct {
	// Slim is whether the skin is worn by the slim player model, whose arms are 3 skin pixels wide, rather than the
	// regular one, whose arms are 4 skin pixels wide. The game reads it from the metadata of the player's skin.
	Slim bool
}
