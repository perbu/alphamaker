package main

import (
	"image/png"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func copyFile(t *testing.T, src, dst string) {
	t.Helper()
	in, err := os.Open(src)
	if err != nil {
		t.Fatal(err)
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	if _, err := io.Copy(out, in); err != nil {
		t.Fatal(err)
	}
}

func TestRun(t *testing.T) {
	src := filepath.Join("testdata", "test.png")
	tmp := filepath.Join(t.TempDir(), "test.png")
	copyFile(t, src, tmp)

	// Load original to count fully opaque pixels
	origFile, err := os.Open(src)
	if err != nil {
		t.Fatal(err)
	}
	origImg, err := png.Decode(origFile)
	origFile.Close()
	if err != nil {
		t.Fatal(err)
	}
	bounds := origImg.Bounds()
	opaqueBeforeCount := 0
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			_, _, _, a := origImg.At(x, y).RGBA()
			if a == 0xFFFF {
				opaqueBeforeCount++
			}
		}
	}

	if err := run(tmp, 0); err != nil {
		t.Fatalf("run: %v", err)
	}

	// Load processed image
	procFile, err := os.Open(tmp)
	if err != nil {
		t.Fatal(err)
	}
	procImg, err := png.Decode(procFile)
	procFile.Close()
	if err != nil {
		t.Fatal(err)
	}

	transparentCount := 0
	opaqueAfterCount := 0
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			_, _, _, a := procImg.At(x, y).RGBA()
			if a == 0 {
				transparentCount++
			}
			if a == 0xFFFF {
				opaqueAfterCount++
			}
		}
	}

	if transparentCount == 0 {
		t.Error("expected some pixels to be made transparent")
	}
	if opaqueAfterCount >= opaqueBeforeCount {
		t.Errorf("expected fewer opaque pixels after processing: before=%d after=%d",
			opaqueBeforeCount, opaqueAfterCount)
	}
	t.Logf("pixels: total=%d, transparent=%d, opaque before=%d, opaque after=%d",
		bounds.Dx()*bounds.Dy(), transparentCount, opaqueBeforeCount, opaqueAfterCount)
}

func TestRunWithTolerance(t *testing.T) {
	src := filepath.Join("testdata", "test.png")

	tmpExact := filepath.Join(t.TempDir(), "exact.png")
	tmpTolerant := filepath.Join(t.TempDir(), "tolerant.png")
	copyFile(t, src, tmpExact)
	copyFile(t, src, tmpTolerant)

	if err := run(tmpExact, 0); err != nil {
		t.Fatalf("run exact: %v", err)
	}
	if err := run(tmpTolerant, 30); err != nil {
		t.Fatalf("run tolerant: %v", err)
	}

	exactTransparent := countTransparent(t, tmpExact)
	tolerantTransparent := countTransparent(t, tmpTolerant)

	if tolerantTransparent <= exactTransparent {
		t.Errorf("tolerance=30 should make more pixels transparent than tolerance=0: exact=%d tolerant=%d",
			exactTransparent, tolerantTransparent)
	}
	t.Logf("transparent pixels: exact=%d, tolerant=%d", exactTransparent, tolerantTransparent)
}

func countTransparent(t *testing.T, path string) int {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	bounds := img.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			_, _, _, a := img.At(x, y).RGBA()
			if a == 0 {
				count++
			}
		}
	}
	return count
}
