package skin

import "math"

var (
	// emptySpan is a span holding no pixel, which grows to hold any span added to it
	emptySpan span = span{from: math.MaxInt, to: math.MinInt}
)

// span is a range of pixels along a row of a canvas, from from up to but not including to.
type span struct {
	from int
	to   int
}

// Empty returns whether the span holds no pixel.
func (s span) Empty() bool {
	return s.from >= s.to
}
