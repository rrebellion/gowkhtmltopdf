package pdf

import (
	"bytes"
	"image"
	"image/color"
	"testing"
)

const (
	testPixelStride = 37
	testPixelOffset = 11
)

// renderImagePixelsReference independently converts to straight-alpha NRGBA.
// PDF stores that RGB separately from its alpha mask.
func renderImagePixelsReference(t *testing.T, img image.Image, bounds image.Rectangle, grayscale bool) ([]byte, bool) {
	t.Helper()

	width, height := bounds.Dx(), bounds.Dy()
	rgba := make([]byte, width*height*rgbChannels)
	hasAlpha := false

	for pixelY := range height {
		for pixelX := range width {
			pixel, ok := color.NRGBAModel.Convert(
				img.At(bounds.Min.X+pixelX, bounds.Min.Y+pixelY),
			).(color.NRGBA)
			if !ok {
				t.Fatal("NRGBA conversion returned an unexpected color type")
			}

			red, green, blue := pixel.R, pixel.G, pixel.B
			off := (pixelY*width + pixelX) * rgbChannels

			if grayscale {
				v := byte(lumaR*float64(red) + lumaG*float64(green) + lumaB*float64(blue))
				rgba[off], rgba[off+1], rgba[off+2] = v, v, v
			} else {
				rgba[off] = red
				rgba[off+1] = green
				rgba[off+2] = blue
			}

			if pixel.A < maxUint8 {
				hasAlpha = true
			}
		}
	}

	return rgba, hasAlpha
}

// renderAlphaMaskReference is the generic oracle for renderAlphaMask.
func renderAlphaMaskReference(img image.Image, bounds image.Rectangle) []byte {
	width, height := bounds.Dx(), bounds.Dy()
	mask := make([]byte, width*height)

	for yy := range height {
		for xx := range width {
			_, _, _, alpha := img.At(bounds.Min.X+xx, bounds.Min.Y+yy).RGBA()
			mask[yy*width+xx] = byte(alpha >> bitsPerByte)
		}
	}

	return mask
}

func filledRGBA(bounds image.Rectangle) *image.RGBA {
	img := image.NewRGBA(bounds)

	for i := range img.Pix {
		img.Pix[i] = byte(i*testPixelStride + testPixelOffset)
	}

	return img
}

func opaqueRGBA(bounds image.Rectangle) *image.RGBA {
	img := image.NewRGBA(bounds)

	for i := range img.Pix {
		img.Pix[i] = maxUint8
	}

	return img
}

func filledNRGBA(bounds image.Rectangle) *image.NRGBA {
	img := image.NewNRGBA(bounds)

	for i := range img.Pix {
		img.Pix[i] = byte(i*testPixelStride + testPixelOffset)
	}

	return img
}

func filledGray(bounds image.Rectangle) *image.Gray {
	img := image.NewGray(bounds)

	for i := range img.Pix {
		img.Pix[i] = byte(i*testPixelStride + testPixelOffset)
	}

	return img
}

func TestRenderImagePixelsConcreteAccessorsBitExact(t *testing.T) {
	t.Parallel()

	// Non-zero bounds.Min proves the fast paths honor the sampling origin.
	bounds := image.Rect(3, 5, 3+7, 5+5)

	cases := []struct {
		name string
		img  image.Image
	}{
		{name: "RGBA", img: filledRGBA(bounds)},
		{name: "RGBA-opaque", img: opaqueRGBA(bounds)},
		{name: "NRGBA", img: filledNRGBA(bounds)},
		{name: "Gray", img: filledGray(bounds)},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			for _, grayscale := range []bool{false, true} {
				got, gotAlpha := renderImagePixels(testCase.img, bounds, grayscale)
				want, wantAlpha := renderImagePixelsReference(t, testCase.img, bounds, grayscale)

				if gotAlpha != wantAlpha {
					t.Fatalf("grayscale=%v: hasAlpha = %v, want %v", grayscale, gotAlpha, wantAlpha)
				}

				if !bytes.Equal(got, want) {
					t.Fatalf("grayscale=%v: pixels differ from the generic path", grayscale)
				}
			}

			gotMask := renderAlphaMask(testCase.img, bounds)
			wantMask := renderAlphaMaskReference(testCase.img, bounds)

			if !bytes.Equal(gotMask, wantMask) {
				t.Fatalf("alpha mask differs from the generic path")
			}
		})
	}
}

func TestRenderImagePixelsSubImageBounds(t *testing.T) {
	t.Parallel()

	// A sub-image keeps a non-zero Rect over a larger backing Pix; the fast
	// path must read through RGBAAt/NRGBAAt offsets, not Pix[0].
	base := filledRGBA(image.Rect(0, 0, 12, 9))
	sub, ok := base.SubImage(image.Rect(2, 1, 9, 6)).(*image.RGBA)

	if !ok {
		t.Fatal("RGBA sub-image lost its concrete type")
	}

	bounds := sub.Bounds()

	got, gotAlpha := renderImagePixels(sub, bounds, false)
	want, wantAlpha := renderImagePixelsReference(t, sub, bounds, false)

	if gotAlpha != wantAlpha {
		t.Fatalf("hasAlpha = %v, want %v", gotAlpha, wantAlpha)
	}

	if !bytes.Equal(got, want) {
		t.Fatal("sub-image pixels differ from the generic path")
	}

	gotMask, wantMask := renderAlphaMask(sub, bounds), renderAlphaMaskReference(sub, bounds)
	if !bytes.Equal(gotMask, wantMask) {
		t.Fatal("sub-image alpha mask differs from the generic path")
	}
}

func TestRenderImagePixelsDoesNotApplyAlphaTwice(t *testing.T) {
	t.Parallel()

	img := image.NewNRGBA(image.Rect(0, 0, 4, 1))
	for i, alpha := range []uint8{32, 64, 128, 255} {
		img.SetNRGBA(i, 0, color.NRGBA{R: 47, G: 103, B: 187, A: alpha})
	}
	pixels, hasAlpha := renderImagePixels(img, img.Bounds(), false)

	if !hasAlpha {
		t.Fatal("alpha mask was lost")
	}

	for i := range 4 {
		if !bytes.Equal(pixels[i*3:i*3+3], []byte{47, 103, 187}) {
			t.Fatalf("pixel %d RGB=%v, want straight #2f67bb independent of alpha", i, pixels[i*3:i*3+3])
		}
	}

	if got := renderAlphaMask(img, img.Bounds()); !bytes.Equal(got, []byte{32, 64, 128, 255}) {
		t.Fatalf("mask=%v", got)
	}
}
