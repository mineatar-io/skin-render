package skin

import (
	"image"
	"math"
)

// Render renders the player model wearing the skin, as seen in the view, with the options.
func (s *Skin) Render(view View, opts Options) *image.NRGBA {
	var (
		sc         scene    = newScene(view, opts)
		scale      float64  = opts.scale()
		background uint32   = packColor(opts.Background)
		buf        *buffers = bufferPool.Get().(*buffers)
	)

	defer bufferPool.Put(buf)

	// A view that lines up with the pixels is drawn at a scale of 1 and enlarged, which gives the same image much
	// faster, and which antialiasing would not change
	if sc.aligned && scale == math.Trunc(scale) {
		var (
			width, height int     = sc.Size(1)
			factor        int     = int(scale)
			c             *canvas = buf.Canvas(buf.Pixels(width, height, background), width*4, width, height)
			img, at               = newImage(width*factor, height*factor, opts, background)
		)

		sc.Draw(s, c, 1, buf)
		upscale(img, at, c.pix, c.stride, width, height, factor)

		return img
	}

	var (
		width, height int = sc.Size(scale)
		samples       int = min(max(opts.Antialias, 1), maxAntialias)
		img, at           = newImage(width, height, opts, background)
	)

	if samples == 1 {
		sc.Draw(s, buf.Canvas(img.Pix[img.PixOffset(at.X, at.Y):], img.Stride, width, height), scale, buf)

		return img
	}

	// Antialiasing draws the scene larger, then shrinks it to the size of the image
	var (
		largeWidth  int     = width * samples
		largeHeight int     = height * samples
		c           *canvas = buf.Canvas(buf.Pixels(largeWidth, largeHeight, background), largeWidth*4, largeWidth, largeHeight)
	)

	sc.Draw(s, c, scale*float64(samples), buf)
	downsample(img, at, c.pix, c.stride, width, height, samples)

	return img
}

// RenderFace renders the face of the player, flat, see FaceView.
func (s *Skin) RenderFace(opts Options) *image.NRGBA {
	return s.Render(FaceView, opts)
}

// RenderHead renders the head of the player isometrically, see HeadView.
func (s *Skin) RenderHead(opts Options) *image.NRGBA {
	return s.Render(HeadView, opts)
}

// RenderBody renders the whole player isometrically, see BodyView.
func (s *Skin) RenderBody(opts Options) *image.NRGBA {
	return s.Render(BodyView, opts)
}

// RenderFrontBody renders the front of the whole player, flat, see FrontBodyView.
func (s *Skin) RenderFrontBody(opts Options) *image.NRGBA {
	return s.Render(FrontBodyView, opts)
}

// RenderBackBody renders the back of the whole player, flat, see BackBodyView.
func (s *Skin) RenderBackBody(opts Options) *image.NRGBA {
	return s.Render(BackBodyView, opts)
}

// RenderLeftBody renders the left side of the whole player, flat, see LeftBodyView.
func (s *Skin) RenderLeftBody(opts Options) *image.NRGBA {
	return s.Render(LeftBodyView, opts)
}

// RenderRightBody renders the right side of the whole player, flat, see RightBodyView.
func (s *Skin) RenderRightBody(opts Options) *image.NRGBA {
	return s.Render(RightBodyView, opts)
}

// newImage returns the image a render of the size is placed on, filled with the packed background color, along with
// where the render goes on it. The image is larger than the render by the padding on every side, and square if the
// options ask for it.
func newImage(width, height int, opts Options, background uint32) (*image.NRGBA, image.Point) {
	var (
		padding     int         = max(opts.Padding, 0)
		at          image.Point = image.Pt(padding, padding)
		imageWidth  int         = width + 2*padding
		imageHeight int         = height + 2*padding
	)

	if opts.Square {
		size := max(imageWidth, imageHeight)

		at = at.Add(image.Pt((size-imageWidth)/2, (size-imageHeight)/2))
		imageWidth, imageHeight = size, size
	}

	img := image.NewNRGBA(image.Rect(0, 0, imageWidth, imageHeight))

	if background != 0 {
		fill(img.Pix, img.Stride, imageWidth, imageHeight, background)
	}

	return img, at
}
