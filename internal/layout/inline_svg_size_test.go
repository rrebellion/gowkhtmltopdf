package layout

import (
	"bytes"
	"fmt"
	"image/color"
	"image/png"
	"math"
	"strings"
	"testing"

	"github.com/rrebellion/gowkhtmltopdf/internal/css"
	"github.com/rrebellion/gowkhtmltopdf/internal/html"
)

func TestInlineSVGContainingBlockSize(t *testing.T) {
	t.Parallel()

	for _, zoom := range []float64{0.8, 1, 2} {
		for _, testCase := range []struct {
			name       string
			attrs, css string
			cbW, cbH   float64
			wantW      float64
			wantH      float64
		}{
			{"percent", `viewBox="0 0 125 20"`, "width:100%;height:100%", 90, 12, 90, 12},
			{"partial-percent", `viewBox="0 0 2 1"`, "width:50%;height:25%", 200, 80, 100, 20},
			{"indefinite-width", `viewBox="0 0 125 20"`, "width:100%;height:100%", -1, 12, 75, 12},
			{"indefinite-height", `viewBox="0 0 2 1"`, "width:100%;height:100%", 90, -1, 90, 45},
			{"attributes", `width="120" height="24"`, "", -1, -1, 90, 18},
			{"attribute-percent", `width="50%" height="25%"`, "", 200, 80, 100, 20},
			{"css-over-attributes", `width="120" height="24"`, "width:40pt;height:10pt", 200, 80, 40, 10},
			{"one-axis", `viewBox="0 0 4 1"`, "height:10pt", -1, -1, 40, 10},
			{"absolute-units", `width="1in" height="0.5in"`, "", -1, -1, 72, 36},
			{"zero", `viewBox="0 0 2 1"`, "width:0;height:0", 90, 12, 0, 0},
			{"zero-parent", `viewBox="0 0 2 1"`, "width:100%;height:100%", 0, 0, 0, 0},
			{"border-box", `viewBox="0 0 2 1"`,
				"width:100pt;height:40pt;box-sizing:border-box;padding:5pt;border:1pt solid",
				200, 80, 88, 28},
			{"max-width", `viewBox="0 0 2 1"`, "width:100pt;max-width:50pt", -1, -1, 50, 25},
			{"max-height", `viewBox="0 0 2 1"`, "width:100pt;max-height:20pt", -1, -1, 40, 20},
			{"intrinsic-max-percent", `viewBox="0 0 2 1"`, "height:10pt;max-width:1%", -1, -1, 20, 10},
		} {
			t.Run(fmt.Sprintf("%s/zoom=%g", testCase.name, zoom), func(t *testing.T) {
				t.Parallel()

				source := `<html><body><svg ` + testCase.attrs + ` style="` + testCase.css + `"/></body></html>`
				eng, node := inlineSVGTestEngine(t, source, nil)
				eng.scale = zoom
				eng.opts = Options{Width: 900, Height: 1200}
				// An unrelated outer image context must not constrain an
				// intrinsic SVG measurement with an indefinite width.
				eng.imgMaxW = 1
				cbW, cbH := testCase.cbW, testCase.cbH

				if cbW >= 0 {
					cbW *= zoom
				}

				if cbH >= 0 {
					cbH *= zoom
				}
				got := eng.inlineSVGSize(node, eng.styleVal(node), cbW, cbH)

				if !near(got.w, testCase.wantW*zoom) || !near(got.h, testCase.wantH*zoom) {
					t.Fatalf("size=%gx%g, want %gx%g", got.w, got.h, testCase.wantW*zoom, testCase.wantH*zoom)
				}
			})
		}
	}
}

func TestInlineSVGIntrinsicTableMeasureDoesNotBorrowViewport(t *testing.T) {
	t.Parallel()

	source := `<html><body><table><tr><td><div class="logo">` +
		`<svg viewBox="0 0 125 20"/></div></td></tr></table></body></html>`

	for _, testCase := range []struct {
		name string
		css  string
		want float64
	}{
		{"no-cell-padding", "td{padding:0}", 75},
		// The UA stylesheet gives table cells 1px padding on each side.
		{"default-cell-padding", "", 75 + 2*pxToPt(1)},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			cssText := testCase.css + `.logo{display:flex;height:16px} svg{width:100%;height:100%}`
			for _, viewport := range []float64{400, 800, 1600} {
				eng, node := inlineSVGTestEngine(t, source, sheet(t, cssText))
				eng.opts = Options{Width: viewport, Height: 1200}
				cell := node.Parent.Parent
				minW, maxW := eng.measureCellMinMax(cell, eng.styleVal(cell))

				if !near(minW, testCase.want) || !near(maxW, testCase.want) {
					t.Fatalf("viewport=%g: intrinsic width=%g..%g, want %gpt from logo and cell padding",
						viewport, minW, maxW, testCase.want)
				}
			}
		})
	}
}

func TestInlineSVGPercentLogoKeepsTableColumnsVisible(t *testing.T) {
	t.Parallel()

	source := `<html><body><table><tr>
<th><div class="logo"><svg viewBox="0 0 125 20" fill="currentColor"><path d="M0 0H125V20H0Z"/></svg></div></th>
<th>Signer</th><th>Number</th><th>Date</th>
</tr><tr><td>Signature</td><td>Alice</td><td>10001</td><td>2026-11-17</td></tr>
</table></body></html>`
	stylesheet := sheet(t, `
body{margin:0;color:#2f67bb;font-size:8pt}
table{width:400pt;border-spacing:0}
tr,th,td{display:flex}
th,td{width:100pt;padding:0}
.logo{display:flex;align-items:center;height:16px}
.logo svg{width:100%;height:100%}`)

	for _, viewport := range []float64{450, 900} {
		res := layoutHTMLAtViewport(t, source, viewport, 1200, stylesheet)
		images := opsOfKind(res, OpImage)

		if len(images) != 1 {
			t.Fatalf("viewport=%g: got %d SVG images, want 1", viewport, len(images))
		}

		if images[0].W > 110 || !near(images[0].H, 12) {
			t.Fatalf("viewport=%g: logo=%gx%g, want cell-sized width and 12pt height", viewport, images[0].W, images[0].H)
		}

		for _, operation := range res.Ops {
			if operation.Kind == OpText && operation.X+operation.W > 400.1 {
				t.Fatalf("table text outside its 400pt width: %+v", operation)
			}
		}
	}
}

//nolint:cyclop // Validate raster dimensions and the visible content bounds together.
func TestInlineSVGRasterUsesResolvedViewport(t *testing.T) {
	t.Parallel()

	for _, aspect := range []string{"xMidYMid meet", "none"} {
		source := `<html><body><svg viewBox="0 0 10 10" preserveAspectRatio="` + aspect +
			`" style="width:200px;height:100px"><rect width="10" height="10" fill="#2f67bb"/></svg></body></html>`
		eng, node := inlineSVGTestEngine(t, source, nil)
		boxNode := eng.buildInlineSVG(node, eng.styleVal(node), 0, 0, false)

		if !near(boxNode.w, 150) || !near(boxNode.height, 75) {
			t.Fatalf("SVG CSS size=%gx%g, want 150x75pt", boxNode.w, boxNode.height)
		}

		if boxNode.img == nil || len(boxNode.img.data) == 0 {
			t.Fatal("SVG raster missing")
		}
		img, err := png.Decode(bytes.NewReader(boxNode.img.data))

		if err != nil {
			t.Fatal(err)
		}
		bounds := img.Bounds()

		if math.Abs(float64(bounds.Dx())/float64(bounds.Dy())-2) > 0.02 {
			t.Fatalf("raster bounds=%v, want 2:1 viewport", bounds)
		}
		minX, minY, maxX, maxY := bounds.Max.X, bounds.Max.Y, bounds.Min.X, bounds.Min.Y

		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				_, _, _, alpha := img.At(x, y).RGBA()
				if alpha > 0 {
					minX, minY = min(minX, x), min(minY, y)
					maxX, maxY = max(maxX, x), max(maxY, y)
				}
			}
		}
		ratio := float64(maxX-minX+1) / float64(maxY-minY+1)
		want := 1.0

		if aspect == "none" {
			want = 2
		}

		if math.Abs(ratio-want) > 0.03 {
			t.Fatalf("preserveAspectRatio=%s: visible ratio=%g, want %g", aspect, ratio, want)
		}
	}
}

func TestInlineSVGPresentationCascadeAndCurrentColor(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		name, attrs, css, want string
	}{
		{"inherited-html-color", `fill="currentColor"`, `body{color:#2f67bb}`, `fill="#2f67bb"`},
		{"css-over-attribute", `fill="#ff0000"`, `svg{fill:#00aa77}`, `fill="#00aa77"`},
		{"inline-over-attribute", `fill="#ff0000" style="fill:#00aa77"`, "", `fill="#00aa77"`},
		{"explicit-color", `color="#00aa77" fill="currentColor"`, `body{color:#2f67bb}`, `fill="#00aa77"`},
		{"css-color", `color="#ff0000" fill="currentColor"`, `svg{color:#00aa77}`, `fill="#00aa77"`},
		{"explicit-fill", `fill="#ff0000"`, `body{color:#2f67bb}`, `fill="#ff0000"`},
		{"paint-server", `fill="url(#gradient)"`, `body{color:#2f67bb}`, `fill="url(#gradient)"`},
		{"css-over-paint-server", `fill="url(#gradient)"`, `svg{fill:#00aa77}`, `fill="#00aa77"`},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			source := `<html><body><svg width="10" height="10" ` + testCase.attrs +
				`><rect width="10" height="10"/></svg></body></html>`
			eng, node := inlineSVGTestEngine(t, source, sheet(t, testCase.css))
			got := string(eng.serializeInlineSVG(node))

			if !strings.Contains(got, testCase.want) {
				t.Fatalf("SVG missing %s: %s", testCase.want, got)
			}

			if testCase.name == "inherited-html-color" {
				img := eng.buildInlineSVG(node, eng.styleVal(node), 0, 0, false)
				raster, err := png.Decode(bytes.NewReader(img.img.data))

				if err != nil {
					t.Fatal(err)
				}
				r, g, b, a := raster.At(raster.Bounds().Dx()/2, raster.Bounds().Dy()/2).RGBA()

				if a == 0 || r>>8 != 47 || g>>8 != 103 || b>>8 != 187 {
					t.Fatalf("raster color=(%d,%d,%d,%d), want opaque #2f67bb", r, g, b, a)
				}
			}
		})
	}
}

func TestInlineSVGPresentationAttributesDoNotShareMemoEntries(t *testing.T) {
	t.Parallel()

	source := `<html><body><svg width="20" height="10">
<rect width="10" height="10" fill="#ff0000"/>
<rect x="10" width="10" height="10" fill="#0000ff"/>
</svg></body></html>`
	eng, node := inlineSVGTestEngine(t, source, nil)
	got := string(eng.serializeInlineSVG(node))

	if !strings.Contains(got, `fill="#ff0000"`) || !strings.Contains(got, `fill="#0000ff"`) {
		t.Fatalf("sibling SVG presentation attributes shared a cached style: %s", got)
	}
}

func TestInlineSVGInheritedPaintKeywords(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		name, source, want string
	}{
		{
			"current-color",
			`<svg width="10" height="10" fill="currentColor" stroke="currentColor" ` +
				`style="color:#2f67bb"><rect width="10" height="10" style="color:#00aa77"/></svg>`,
			`fill="#00aa77"`,
		},
		{
			"current-stroke",
			`<svg width="10" height="10" stroke="currentColor" ` +
				`style="color:#2f67bb"><rect width="10" height="10" style="color:#00aa77"/></svg>`,
			`stroke="#00aa77"`,
		},
		{
			"none",
			`<svg width="10" height="10" fill="none" stroke="none"><rect width="10" height="10" style="fill-opacity:1"/></svg>`,
			`fill="none"`,
		},
		{
			"override-none",
			`<svg width="10" height="10" fill="none"><rect width="10" height="10" style="fill:#00aa77"/></svg>`,
			`fill="#00aa77"`,
		},
		{
			"inherit-opacity",
			`<svg width="10" height="10" fill-opacity="0.5"><rect width="10" height="10" fill="#00aa77"/></svg>`,
			`fill-opacity="0.5"`,
		},
		{
			"override-opacity",
			`<svg width="10" height="10" fill-opacity="0.5"><rect width="10" height="10" fill-opacity="1"/></svg>`,
			`fill-opacity="1"`,
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			eng, node := inlineSVGTestEngine(t, `<html><body>`+testCase.source+`</body></html>`, nil)
			got := string(eng.serializeInlineSVG(node))
			start := strings.Index(got, "<rect")

			if start < 0 || !strings.Contains(got[start:], testCase.want) {
				t.Fatalf("child paint keyword lost during inheritance: want %s in %s", testCase.want, got)
			}
		})
	}
}

//nolint:cyclop // Each input checks serialization and the resulting raster for the same invariant.
func TestInlineSVGDoesNotInventStrokeFromDefaultOpacity(t *testing.T) {
	t.Parallel()

	for _, paint := range []string{
		`fill="currentColor"`,
		`fill="currentColor" stroke="none"`,
		`style="fill:currentColor;stroke:none;stroke-opacity:0.5"`,
	} {
		source := `<html><body style="color:#2f67bb"><svg width="40" height="40" viewBox="0 0 10 10" ` +
			paint + `><path d="M2 2H8V8H2Z"/></svg></body></html>`
		eng, node := inlineSVGTestEngine(t, source, nil)
		serialized := string(eng.serializeInlineSVG(node))

		if strings.Contains(serialized, "stroke-opacity") {
			t.Fatalf("absent/none stroke acquired opacity: %s", serialized)
		}
		boxNode := eng.buildInlineSVG(node, eng.styleVal(node), 0, 0, false)
		raster, err := png.Decode(bytes.NewReader(boxNode.img.data))

		if err != nil {
			t.Fatal(err)
		}
		visible := 0
		bounds := raster.Bounds()

		for pixelY := bounds.Min.Y; pixelY < bounds.Max.Y; pixelY++ {
			for pixelX := bounds.Min.X; pixelX < bounds.Max.X; pixelX++ {
				pixel, validColor := color.NRGBAModel.Convert(
					raster.At(pixelX, pixelY),
				).(color.NRGBA)

				if !validColor {
					t.Fatal("NRGBA conversion returned an unexpected color type")
				}

				if pixel.A < 128 {
					continue
				}

				visible++

				if math.Abs(float64(pixel.R)-47) > 2 || math.Abs(float64(pixel.G)-103) > 2 ||
					math.Abs(float64(pixel.B)-187) > 2 {
					t.Fatalf("unwanted stroke/color at (%d,%d): %+v", pixelX, pixelY, pixel)
				}
			}
		}

		if visible == 0 {
			t.Fatal("SVG unexpectedly empty")
		}
	}
}

func inlineSVGTestEngine(t *testing.T, source string, stylesheet *css.Stylesheet) (*engine, *html.Node) {
	t.Helper()
	root := mustParse(t, source)
	var sheets []*css.Stylesheet

	if stylesheet != nil {
		sheets = append(sheets, stylesheet)
	}
	styles := resolveStyles(root, sheets, "print", 500, 800)
	eng := &engine{styles: styles, scale: 1}
	var node *html.Node
	root.Walk(func(n *html.Node) {
		if node == nil && n.Type == html.ElementNode && n.Name == cssTagSVG {
			node = n
		}
	})

	if node == nil {
		t.Fatal("SVG missing")
	}

	return eng, node
}
