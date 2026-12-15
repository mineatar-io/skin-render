package skin

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/png"
	"sync"

	// Used to embed the default skins
	_ "embed"
)

var (
	//go:embed steve.png
	steveData []byte
	//go:embed alex.png
	alexData []byte
	// defaultSkins are Steve and Alex, the default regular and slim skins, decoded the first time they are used
	defaultSkins = sync.OnceValue(func() [2]*Skin {
		return [2]*Skin{mustDecode(steveData, SkinOptions{}), mustDecode(alexData, SkinOptions{Slim: true})}
	})
)

// Skin is a Minecraft skin prepared to be rendered the way the game draws it. Create one with New or Default. A Skin
// never changes, so it can be rendered any number of times, concurrently.
type Skin struct {
	// texture is the texture of the skin, see New()
	texture texture
	// slim is whether the skin is worn by the slim player model, whose arms are 3 skin pixels wide instead of 4
	slim bool
	// emptyOverlay has the bit part*6+side set for every side of the overlay whose texture is fully transparent, in the
	// order of Parts and cuboidSides(), which are not drawn
	emptyOverlay uint64
}

// New prepares the skin image for rendering with the options. The image must be 64x64, or 64x32 for a legacy skin,
// which is given a left arm and left leg mirrored from its right ones. Like in the game, the base layer is made fully
// opaque, the overlay of a legacy skin is cleared if it has no transparent pixel, and pixels of the overlay that are
// almost transparent are not drawn.
func New(img image.Image, opts SkinOptions) (*Skin, error) {
	bounds := img.Bounds()

	if bounds.Dx() != textureSize || (bounds.Dy() != textureSize && bounds.Dy() != legacyTextureHeight) {
		return nil, fmt.Errorf("invalid skin dimensions (received=%dx%d, expected=64x64 or 64x32)", bounds.Dx(), bounds.Dy())
	}

	s := &Skin{slim: opts.Slim}

	s.texture.Read(img)

	if bounds.Dy() == legacyTextureHeight {
		s.texture.MirrorLimbs()
		s.texture.ClearOpaqueOverlay()
	}

	for _, area := range opaqueAreas {
		s.texture.SetOpaque(area)
	}

	s.texture.DiscardFaint()

	for i, p := range model(opts.Slim) {
		for j, outer := range p.Sides(true, 0) {
			if s.texture.IsTransparent(outer.texture) {
				s.emptyOverlay |= 1 << (i*6 + j)
			}
		}
	}

	return s, nil
}

// Default returns the default skin of the player model the options give: Alex for the slim one, and Steve for the
// regular one.
func Default(opts SkinOptions) *Skin {
	if opts.Slim {
		return defaultSkins()[1]
	}

	return defaultSkins()[0]
}

// Slim returns whether the skin is worn by the slim player model, whose arms are 3 skin pixels wide instead of 4.
func (s *Skin) Slim() bool {
	return s.slim
}

// Image returns the 64x64 texture of the skin the way the game reads it, see New().
func (s *Skin) Image() *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, textureSize, textureSize))

	for i, c := range s.texture {
		binary.LittleEndian.PutUint32(img.Pix[i*4:], c)
	}

	return img
}

// mustDecode returns the skin in the PNG data, prepared with the options, and panics if it is not a valid skin.
func mustDecode(data []byte, opts SkinOptions) *Skin {
	img, err := png.Decode(bytes.NewReader(data))

	if err != nil {
		panic(err)
	}

	s, err := New(img, opts)

	if err != nil {
		panic(err)
	}

	return s
}
