package main

import (
	"flag"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"os"
	"time"

	"github.com/mineatar-io/skin-render/v2"
)

var (
	inputFile string
	opts      Options = Options{}
)

type Options struct {
	Type      string
	Scale     int
	NoOverlay bool
	Slim      bool
	Square    bool
	Output    string
	Verbose   bool
}

func init() {
	flag.StringVar(&opts.Type, "t", "body", "The type of image to render (face, head, body, front, back, left, right)")
	flag.StringVar(&opts.Type, "type", "body", "Alias of -t")
	flag.IntVar(&opts.Scale, "s", 16, "The scale of the rendered output image")
	flag.IntVar(&opts.Scale, "scale", 16, "Alias of -s")
	flag.BoolVar(&opts.NoOverlay, "O", false, "Disables the overlay layer of the resulting image")
	flag.BoolVar(&opts.NoOverlay, "no-overlay", false, "Alias of -O")
	flag.BoolVar(&opts.Slim, "S", false, "Enable this option if the input skin image is slim")
	flag.BoolVar(&opts.Slim, "slim", false, "Alias of -S")
	flag.BoolVar(&opts.Square, "square", false, "Forces the output image to be square")
	flag.StringVar(&opts.Output, "o", "output.png", "The file to write the output image to")
	flag.StringVar(&opts.Output, "output", "output.png", "Alias of -o")
	flag.BoolVar(&opts.Verbose, "V", false, "Prints extra debug information")
	flag.BoolVar(&opts.Verbose, "verbose", false, "Alias of -V")

	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "Usage: %s [options] <input file>\n", os.Args[0])
		flag.PrintDefaults()
	}

	flag.Parse()

	if flag.NArg() < 1 {
		fmt.Println("missing input file argument")

		os.Exit(1)
	}

	inputFile = flag.Arg(0)
}

func readInputFile() (*image.NRGBA, error) {
	f, err := os.Open(inputFile)

	if err != nil {
		return nil, err
	}

	defer f.Close()

	img, err := png.Decode(f)

	if err != nil {
		return nil, err
	}

	output := image.NewNRGBA(img.Bounds())
	draw.Draw(output, img.Bounds(), img, image.Pt(0, 0), draw.Src)

	return output, nil
}

func writeOutputImage(fileName string, img image.Image) error {
	f, err := os.Create(fileName)

	if err != nil {
		return err
	}

	if err = png.Encode(f, img); err != nil {
		f.Close()

		return err
	}

	return f.Close()
}

func main() {
	if opts.Verbose {
		fmt.Printf(
			"Using options:\n - Input: %s\n - Output: %s\n - Scale: %d\n - Overlay: %t\n - Slim: %t\n",
			inputFile,
			opts.Output,
			opts.Scale,
			!opts.NoOverlay,
			opts.Slim,
		)
	}

	t := time.Now()

	skinImage, err := readInputFile()

	if err != nil {
		panic(err)
	}

	if opts.Verbose {
		fmt.Printf("Read input image (%s)\n", time.Since(t).Round(time.Microsecond))
	}

	var (
		result  *image.NRGBA = nil
		options skin.Options = skin.Options{
			Scale:   opts.Scale,
			Overlay: !opts.NoOverlay,
			Slim:    opts.Slim,
			Square:  opts.Square,
		}
	)

	t = time.Now()

	switch opts.Type {
	case "face":
		{
			result = skin.RenderFace(skinImage, options)

			break
		}
	case "head":
		{
			result = skin.RenderHead(skinImage, options)

			break
		}
	case "body":
		{
			result = skin.RenderBody(skinImage, options)

			break
		}
	case "front":
		{
			result = skin.RenderFrontBody(skinImage, options)

			break
		}
	case "back":
		{
			result = skin.RenderBackBody(skinImage, options)

			break
		}
	case "left":
		{
			result = skin.RenderLeftBody(skinImage, options)

			break
		}
	case "right":
		{
			result = skin.RenderRightBody(skinImage, options)

			break
		}
	default:
		{
			fmt.Printf("unknown --type value: %s\n", opts.Type)

			os.Exit(1)
		}
	}

	if opts.Verbose {
		fmt.Printf("Generated result image (%s)\n", time.Since(t).Round(time.Microsecond))
	}

	t = time.Now()

	if err = writeOutputImage(opts.Output, result); err != nil {
		panic(err)
	}

	if opts.Verbose {
		fmt.Printf("Wrote output image (%s)\n", time.Since(t).Round(time.Microsecond))
	}
}
