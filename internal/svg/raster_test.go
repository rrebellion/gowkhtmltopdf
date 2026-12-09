package svg_test

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"

	"github.com/rrebellion/gowkhtmltopdf/internal/svg"
)

// Tests exercise the canvas-only Rasterize path (tdewolff/canvas).

func TestRasterizeRect(t *testing.T) {
	t.Parallel()

	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20" viewBox="0 0 40 20">
  <rect x="0" y="0" width="40" height="20" fill="#0645ad"/>
</svg>`)

	png, width, height, err := svg.Rasterize(src, 256)
	if err != nil {
		t.Fatal(err)
	}

	if width != 160 || height != 80 {
		t.Fatalf("size %dx%d, want 160x80 supersampled pixels", width, height)
	}

	if len(png) < 50 || png[0] != 0x89 {
		t.Fatalf("expected PNG bytes, got %d", len(png))
	}
}

func TestRasterizePreservesPathOutsideViewBox(t *testing.T) {
	t.Parallel()

	src := []byte(
		`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20" viewBox="20 0 20 20">` +
			`<path d="M0 0 L40 0 L40 20 L0 20 Z" fill="#0645ad"/></svg>`,
	)
	pngBytes, width, height, err := svg.Rasterize(src, 256)

	if err != nil {
		t.Fatal(err)
	}

	if width != 160 || height != 80 || len(pngBytes) < 50 {
		t.Fatalf("raster = %dx%d (%d bytes), want supersampled viewport 160x80", width, height, len(pngBytes))
	}
	img, err := png.Decode(bytes.NewReader(pngBytes))

	if err != nil {
		t.Fatal(err)
	}
	bounds := img.Bounds()
	leftPixel, validColor := color.NRGBAModel.Convert(
		img.At(bounds.Min.X, bounds.Min.Y+bounds.Dy()/2),
	).(color.NRGBA)

	if !validColor {
		t.Fatal("NRGBA conversion returned an unexpected color type")
	}

	if leftPixel.A == 0 {
		t.Fatalf("overflowing path did not reach the original viewBox's left edge; bounds=%v", bounds)
	}
	rightPixel, validColor := color.NRGBAModel.Convert(
		img.At(bounds.Max.X-1, bounds.Min.Y+bounds.Dy()/2),
	).(color.NRGBA)

	if !validColor {
		t.Fatal("NRGBA conversion returned an unexpected color type")
	}

	if rightPixel.A != 0 {
		t.Fatalf("overflowing path was stretched across the expanded viewBox; bounds=%v", bounds)
	}
}

func TestRasterizeRendersPathOutsideOriginalViewBox(t *testing.T) {
	t.Parallel()

	src := []byte(
		`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20" viewBox="20 0 20 20">` +
			`<path d="M0 0 L20 0 L20 20 L0 20 Z" fill="#0645ad"/></svg>`,
	)
	pngBytes, _, _, err := svg.Rasterize(src, 256)

	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(pngBytes))

	if err != nil {
		t.Fatal(err)
	}
	found := false

	for pixelY := img.Bounds().Min.Y; pixelY < img.Bounds().Max.Y && !found; pixelY++ {
		for pixelX := img.Bounds().Min.X; pixelX < img.Bounds().Max.X; pixelX++ {
			_, _, _, alpha := img.At(pixelX, pixelY).RGBA()
			if alpha != 0 {
				found = true

				break
			}
		}
	}

	if !found {
		t.Fatalf("path outside original viewBox was not rasterized; bounds=%v", img.Bounds())
	}
}

//nolint:cyclop,lll // Keep the exact captured signing logo as one regression fixture.
func TestRasterizeSigningFooterLogoPaths(t *testing.T) {
	t.Parallel()

	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="140" height="30" viewBox="180 0 225 140"><path d="M387.518 31.0701L400.81 17.959H392.411L380.33 30.2278V17.959H373.541V45.7387H380.33V32.4845L392.459 45.7387H400.937L387.518 31.0701Z" fill="#2f67bb"/><path d="M124.392 10.1553H106.988V45.7381H114.224V34.2162H123.978C131.962 34.2479 137.301 29.4008 137.253 22.0904C137.253 14.923 132.122 10.1553 124.392 10.1553ZM122.846 28.4632H114.24V15.9083H122.846C127.293 15.9083 129.89 18.1968 129.89 22.0904C129.89 26.1111 127.293 28.4632 122.846 28.4632Z" fill="#2f67bb"/><path d="M295.049 27.3666C298.555 26.0158 300.882 23.1075 300.882 19.2774C300.882 13.8105 296.754 10.1553 289.614 10.1553H271.271V45.7381H277.885H278.347H290.124C297.822 45.7381 302.205 41.9875 302.205 35.9961C302.221 31.5939 299.448 28.6062 295.049 27.3666ZM278.363 15.6699H288.403C291.878 15.6699 293.854 17.4021 293.854 20.3422C293.854 23.2823 291.846 25.0145 288.355 25.0145H278.363V15.6699ZM289.041 40.2552H278.347V30.5609H289.041C292.69 30.5609 294.826 32.3727 294.826 35.424C294.842 38.4594 292.69 40.2552 289.041 40.2552Z" fill="#2f67bb"/><path d="M0 0V7.00849L41.9473 10.9498L78.9221 14.0964C79.1452 14.1123 79.1452 14.4461 78.9221 14.462L41.9473 17.6722L0 21.6929V34.1843L41.9473 38.205L78.9221 41.4152C79.1452 41.4311 79.1452 41.7649 78.9221 41.7808L41.9473 44.9274L0 48.8687V55.8772L83.8946 47.8516V35.3285L41.9473 31.3237L4.78123 28.0975C4.5581 28.0816 4.5581 27.7479 4.78123 27.732L41.9473 24.5059L83.8946 20.501V7.97792L0 0Z" fill="#2f67bb"/></svg>`)

	pngBytes, _, _, err := svg.Rasterize(src, 1024)
	if err != nil {
		t.Fatal(err)
	}

	img, err := png.Decode(bytes.NewReader(pngBytes))
	if err != nil {
		t.Fatal(err)
	}
	bounds := img.Bounds()
	var minX, minY, maxX, maxY int
	minX, minY = bounds.Max.X, bounds.Max.Y

	for pixelY := bounds.Min.Y; pixelY < bounds.Max.Y; pixelY++ {
		for pixelX := bounds.Min.X; pixelX < bounds.Max.X; pixelX++ {
			_, _, _, alpha := img.At(pixelX, pixelY).RGBA()
			if alpha == 0 {
				continue
			}

			if pixelX < minX {
				minX = pixelX
			}

			if pixelX > maxX {
				maxX = pixelX
			}

			if pixelY < minY {
				minY = pixelY
			}

			if pixelY > maxY {
				maxY = pixelY
			}
		}
	}

	if maxX-minX < bounds.Dx()/2 || maxY-minY < bounds.Dy()/5 {
		t.Fatalf("signing logo alpha bbox=%d,%d..%d,%d in raster %v; expected expanded original viewBox to preserve logo scale", minX, minY, maxX, maxY, bounds)
	}

	if minX < bounds.Dx()/28 || minX > bounds.Dx()/12 {
		t.Fatalf("signing logo alpha starts at x=%d in raster %v; want the original-viewBox inset without recentering expanded overflow",
			minX, bounds)
	}
}

//nolint:cyclop // The regression checks original viewBox origin, scale, and overflow bounds together.
func TestRasterizeKeepsOverflowAtOriginalViewBoxScaleAndOrigin(t *testing.T) {
	t.Parallel()

	src := []byte(
		`<svg xmlns="http://www.w3.org/2000/svg" width="150" height="40" viewBox="290 0 50 170">` +
			`<path d="M387 31H400V45H387Z" fill="#2f67bb"/>` +
			`<path d="M0 0H84V56H0Z" fill="#2f67bb"/></svg>`,
	)

	pngBytes, width, height, err := svg.Rasterize(src, 1024)
	if err != nil {
		t.Fatal(err)
	}

	img, err := png.Decode(bytes.NewReader(pngBytes))
	if err != nil {
		t.Fatal(err)
	}

	if width != 600 || height != 160 {
		t.Fatalf("raster size=%dx%d, want 600x160", width, height)
	}

	minX, minY, maxX, maxY := alphaBounds(img)
	if minX < 3 || minX > 6 || minY != 0 || maxX < 375 || maxX > 385 || maxY < 48 || maxY > 54 {
		t.Fatalf("visible overflow bounds=%d,%d..%d,%d; want approximately 4,0..380,52", minX, minY, maxX, maxY)
	}
}

func alphaBounds(img image.Image) (int, int, int, int) {
	b := img.Bounds()
	minX, minY, maxX, maxY := b.Max.X, b.Max.Y, b.Min.X, b.Min.Y

	for pixelY := b.Min.Y; pixelY < b.Max.Y; pixelY++ {
		for pixelX := b.Min.X; pixelX < b.Max.X; pixelX++ {
			_, _, _, alpha := img.At(pixelX, pixelY).RGBA()
			if alpha == 0 {
				continue
			}
			minX, minY = min(minX, pixelX), min(minY, pixelY)
			maxX, maxY = max(maxX, pixelX), max(maxY, pixelY)
		}
	}

	return minX, minY, maxX, maxY
}

func TestRasterizePath(t *testing.T) {
	t.Parallel()

	src := []byte(`<svg viewBox="0 0 10 10"><path d="M0 0 L10 0 L10 10 Z" fill="#000"/></svg>`)

	png, width, height, err := svg.Rasterize(src, 128)
	if err != nil {
		t.Fatal(err)
	}

	if width < 1 || height < 1 || len(png) < 40 {
		t.Fatalf("bad raster %dx%d len=%d", width, height, len(png))
	}
}

func TestRasterizeNotSVG(t *testing.T) {
	t.Parallel()

	png, width, height, err := svg.Rasterize([]byte("not an svg"), 64)
	if err == nil {
		t.Fatal("expected error for non-SVG input")
	}

	if png != nil || width != 0 || height != 0 {
		t.Fatalf("on failure want empty result, got png=%v %dx%d", png != nil, width, height)
	}
}

func TestRasterizeBrokenSVG(t *testing.T) {
	t.Parallel()
	// Malformed path can panic inside tdewolff/canvas; Rasterize must recover
	// and return a clean error (no second rasterizer / no shell fallback).
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg"><path d="M this is garbage"/></svg>`)

	png, width, height, err := svg.Rasterize(src, 64)
	if err == nil {
		// If canvas ever starts tolerating this, still require a real image.
		if width < 1 || height < 1 || len(png) < 1 {
			t.Fatalf("success with empty image %dx%d len=%d", width, height, len(png))
		}

		return
	}

	if png != nil || width != 0 || height != 0 {
		t.Fatalf("on error want empty, got png=%v %dx%d err=%v", png != nil, width, height, err)
	}
}
