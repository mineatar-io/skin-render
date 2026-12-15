// Command skin-render renders a Minecraft skin from a PNG file into a PNG image.
package main

import (
	"errors"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"strconv"
	"time"

	"github.com/mineatar-io/skin-render/v3"
)

var (
	// views are the views the -view flag chooses from
	views = map[string]skin.View{
		"face":  skin.FaceView,
		"head":  skin.HeadView,
		"body":  skin.BodyView,
		"front": skin.FrontBodyView,
		"back":  skin.BackBodyView,
		"left":  skin.LeftBodyView,
		"right": skin.RightBodyView,
	}
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)

		os.Exit(1)
	}
}

// run renders the skin file as the flags ask.
func run() error {
	var (
		viewName    = flag.String("view", "body", "the view to render: face, head, body, front, back, left or right")
		yaw         = flag.Float64("yaw", 0, "the horizontal angle the player is seen from in degrees, replacing the view's")
		pitch       = flag.Float64("pitch", 0, "the vertical angle the player is seen from in degrees, replacing the view's")
		fieldOfView = flag.Float64("fov", 0, "the field of view of a perspective camera in degrees, replacing the view's")
		flat        = flag.Bool("flat", false, "draw the overlay on the base layer instead of floating, replacing the view's")
		scale       = flag.Float64("scale", 8, "the size of a skin pixel in the image, in pixels")
		slim        = flag.Bool("slim", false, "render the skin on the slim player model")
		noOverlay   = flag.Bool("no-overlay", false, "hide the overlay of the skin")
		shading     = flag.Float64("shading", 0, "how much to darken the sides facing away from the light, from 0 to 1")
		antialias   = flag.Int("antialias", 1, "the samples taken along each axis of a pixel to smooth edges")
		background  = flag.String("background", "", "the background color as RRGGBB or RRGGBBAA, transparent if empty")
		padding     = flag.Int("padding", 0, "the space left around the player, in pixels")
		square      = flag.Bool("square", false, "make the image square")
		output      = flag.String("o", "output.png", "the file to write the image to")
		verbose     = flag.Bool("v", false, "print how long each step takes")
	)

	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "Usage: %s [options] <skin file>\n", os.Args[0])
		flag.PrintDefaults()
	}

	flag.Parse()

	if flag.NArg() != 1 {
		flag.Usage()

		return errors.New("expected one skin file")
	}

	view, ok := views[*viewName]

	if !ok {
		return fmt.Errorf("unknown view: %s", *viewName)
	}

	// The angles given on the command line replace those of the view
	flag.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "yaw":
			view.Yaw = *yaw
		case "pitch":
			view.Pitch = *pitch
		case "fov":
			view.FieldOfView = *fieldOfView
		case "flat":
			view.Flat = *flat
		}
	})

	opts := skin.Options{
		Scale:     *scale,
		Shading:   *shading,
		Antialias: *antialias,
		Padding:   *padding,
		Square:    *square,
	}

	if *noOverlay {
		opts.HideOverlay = skin.AllParts
	}

	if len(*background) > 0 {
		c, err := parseColor(*background)

		if err != nil {
			return err
		}

		opts.Background = c
	}

	start := time.Now()
	img, err := readImage(flag.Arg(0))

	if err != nil {
		return err
	}

	s, err := skin.New(img, skin.SkinOptions{Slim: *slim})

	if err != nil {
		return err
	}

	report(*verbose, "Read the skin", start)

	start = time.Now()
	result := s.Render(view, opts)

	report(*verbose, "Rendered the skin", start)

	start = time.Now()

	if err = writeImage(*output, result); err != nil {
		return err
	}

	report(*verbose, "Wrote the image", start)

	return nil
}

// readImage reads the PNG file.
func readImage(name string) (image.Image, error) {
	f, err := os.Open(name)

	if err != nil {
		return nil, err
	}

	defer f.Close()

	return png.Decode(f)
}

// writeImage writes the image to the file as a PNG.
func writeImage(name string, img image.Image) error {
	f, err := os.Create(name)

	if err != nil {
		return err
	}

	if err = png.Encode(f, img); err != nil {
		f.Close()

		return err
	}

	return f.Close()
}

// parseColor returns the color written as RRGGBB or RRGGBBAA in hexadecimal.
func parseColor(value string) (color.NRGBA, error) {
	number, err := strconv.ParseUint(value, 16, 32)

	if err != nil || (len(value) != 6 && len(value) != 8) {
		return color.NRGBA{}, fmt.Errorf("invalid color: %s, expected RRGGBB or RRGGBBAA", value)
	}

	if len(value) == 6 {
		number = number<<8 | 0xff
	}

	return color.NRGBA{R: uint8(number >> 24), G: uint8(number >> 16), B: uint8(number >> 8), A: uint8(number)}, nil
}

// report prints how long the step took since the start, if verbose.
func report(verbose bool, step string, start time.Time) {
	if verbose {
		fmt.Printf("%s (%s)\n", step, time.Since(start).Round(time.Microsecond))
	}
}
