package main

import (
	"flag"
	"fmt"
	"image"
	"image/png"
	"os"
)

func main() {
	tolerance := flag.Int("tolerance", 0, "color distance tolerance (0-255)")
	flag.IntVar(tolerance, "t", 0, "shorthand for -tolerance")
	flag.Parse()

	if flag.NArg() != 1 {
		fmt.Fprintf(os.Stderr, "usage: alphamaker [--tolerance N] <input.png>\n")
		os.Exit(1)
	}

	if *tolerance < 0 || *tolerance > 255 {
		fmt.Fprintf(os.Stderr, "tolerance must be between 0 and 255\n")
		os.Exit(1)
	}

	if err := run(flag.Arg(0), *tolerance); err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}
}

func run(path string, tolerance int) error {
	// Load image
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("open %s: %w", path, err)
	}
	defer f.Close()

	img, err := png.Decode(f)
	if err != nil {
		return fmt.Errorf("decode %s: %w", path, err)
	}

	// Convert to NRGBA
	bounds := img.Bounds()
	nrgba, ok := img.(*image.NRGBA)
	if !ok {
		nrgba = image.NewNRGBA(bounds)
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				nrgba.Set(x, y, img.At(x, y))
			}
		}
	}

	// Find most common color
	freq := make(map[[4]byte]int)
	var dominant [4]byte
	maxCount := 0
	stride := nrgba.Stride
	pix := nrgba.Pix
	w := bounds.Dx()
	h := bounds.Dy()
	for y := range h {
		rowOff := y * stride
		for x := range w {
			off := rowOff + x*4
			key := [4]byte{pix[off], pix[off+1], pix[off+2], pix[off+3]}
			freq[key]++
			if freq[key] > maxCount {
				maxCount = freq[key]
				dominant = key
			}
		}
	}

	// Replace matching pixels with transparency
	tolSq := float64(tolerance) * float64(tolerance)
	replaced := 0
	dr0, dg0, db0 := float64(dominant[0]), float64(dominant[1]), float64(dominant[2])
	for y := range h {
		rowOff := y * stride
		for x := range w {
			off := rowOff + x*4
			dr := float64(pix[off]) - dr0
			dg := float64(pix[off+1]) - dg0
			db := float64(pix[off+2]) - db0
			if dr*dr+dg*dg+db*db <= tolSq {
				pix[off+3] = 0
				replaced++
			}
		}
	}

	// Write output
	out, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create %s: %w", path, err)
	}
	if err := png.Encode(out, nrgba); err != nil {
		out.Close()
		return fmt.Errorf("encode: %w", err)
	}
	if err := out.Close(); err != nil {
		return fmt.Errorf("close %s: %w", path, err)
	}

	total := w * h
	fmt.Printf("Dominant color: #%02X%02X%02X (appeared %d times)\n", dominant[0], dominant[1], dominant[2], maxCount)
	fmt.Printf("Made %d of %d pixels transparent (%.1f%%)\n", replaced, total, float64(replaced)/float64(total)*100)
	return nil
}
