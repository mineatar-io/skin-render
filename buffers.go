package skin

import "sync"

var (
	// bufferPool holds the buffers of finished renders for later renders to reuse
	bufferPool = sync.Pool{New: func() any { return new(buffers) }}
)

// buffers is the memory a render needs only while it runs, which is pooled to save allocating it for every render.
type buffers struct {
	// faces are the faces of the sides of the player model drawn
	faces []face
	// depth, silhouettes and pix back the canvas drawn onto
	depth       []float32
	silhouettes []span
	pix         []uint8
	// canvas is the canvas drawn onto, see Canvas()
	canvas canvas
}

// Canvas returns a canvas of the size, with nothing drawn on it yet, that draws onto the pixels laid out as in
// image.NRGBA with rows stride bytes apart.
func (b *buffers) Canvas(pix []uint8, stride, width, height int) *canvas {
	b.depth = grow(b.depth, width*height)
	b.silhouettes = grow(b.silhouettes, partCount*height)

	clear(b.depth)

	for i := range b.silhouettes {
		b.silhouettes[i] = emptySpan
	}

	b.canvas = canvas{
		pix:         pix,
		stride:      stride,
		width:       width,
		height:      height,
		depth:       b.depth,
		silhouettes: b.silhouettes,
	}

	return &b.canvas
}

// Pixels returns the pixels of an image of the size, laid out as in image.NRGBA without gaps between rows, filled
// with the packed background color.
func (b *buffers) Pixels(width, height int, background uint32) []uint8 {
	b.pix = grow(b.pix, width*height*4)

	fill(b.pix, width*4, width, height, background)

	return b.pix
}

// grow returns the slice resized to the length, reallocated if it is too small.
func grow[T any](s []T, length int) []T {
	if cap(s) < length {
		return make([]T, length)
	}

	return s[:length]
}
