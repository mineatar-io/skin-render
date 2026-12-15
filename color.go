package skin

import "image/color"

const (
	// fullBrightness is the brightness of a side that shading does not darken, see shade()
	fullBrightness uint32 = 256
)

// pack returns the color packed into a number as R | G<<8 | B<<16 | A<<24, with straight alpha, which is how a pixel
// of an image.NRGBA reads as a little-endian number.
func pack(c color.NRGBA) uint32 {
	return packChannels(uint32(c.R), uint32(c.G), uint32(c.B), uint32(c.A))
}

// packChannels returns the red, green, blue and alpha, each from 0 to 255, packed as by pack().
func packChannels(r, g, b, a uint32) uint32 {
	return r | g<<8 | b<<16 | a<<24
}

// packColor returns the color packed, see pack(), or 0 if it is nil or fully transparent.
func packColor(c color.Color) uint32 {
	if c == nil {
		return 0
	}

	value := color.NRGBAModel.Convert(c).(color.NRGBA)

	if value.A == 0 {
		return 0
	}

	return pack(value)
}

// shade returns the packed color with its red, green and blue multiplied by the brightness out of 256, rounded.
func shade(c, brightness uint32) uint32 {
	var (
		r uint32 = ((c&0xff)*brightness + 128) >> 8
		g uint32 = ((c>>8&0xff)*brightness + 128) >> 8
		b uint32 = ((c>>16&0xff)*brightness + 128) >> 8
	)

	return r | g<<8 | b<<16 | c&0xff000000
}

// blend returns the packed color src drawn over the packed color dst, using the Porter-Duff "over" operator.
func blend(dst, src uint32) uint32 {
	var (
		// The weights of both colors are scaled by 255 to stay in integer math
		sourceAlpha       uint32 = src >> 24
		sourceWeight      uint32 = sourceAlpha * 255
		destinationWeight uint32 = (dst >> 24) * (255 - sourceAlpha)
		totalWeight       uint32 = sourceWeight + destinationWeight
		output            uint32 = (totalWeight + 127) / 255 << 24
	)

	for shift := 0; shift < 24; shift += 8 {
		var (
			source      uint32 = (src >> shift) & 0xff
			destination uint32 = (dst >> shift) & 0xff
			channel     uint32 = (source*sourceWeight + destination*destinationWeight + totalWeight/2) / totalWeight
		)

		output |= channel << shift
	}

	return output
}
