package layout

import (
	"math"
	"testing"

	"github.com/rrebellion/gowkhtmltopdf/internal/css"
	"github.com/rrebellion/gowkhtmltopdf/internal/html"
)

func TestBodyCSSZoomScalesGlyphsAndLineSpacing(t *testing.T) {
	t.Parallel()

	const source = `<html><body><p>first</p><p>second</p></body></html>`
	plain := bodyZoomLineLayout(t, source, "")
	zoomed := bodyZoomLineLayout(t, source, "1.27")

	plainFirst, plainSecond := textOp(t, plain, "first"), textOp(t, plain, "second")
	zoomedFirst, zoomedSecond := textOp(t, zoomed, "first"), textOp(t, zoomed, "second")

	if !near(plainFirst.Size*1.27, zoomedFirst.Size) || !near(plainSecond.Size*1.27, zoomedSecond.Size) {
		t.Fatalf("body zoom did not scale glyph sizes: plain %.2f/%.2f, zoomed %.2f/%.2f",
			plainFirst.Size, plainSecond.Size, zoomedFirst.Size, zoomedSecond.Size)
	}

	plainStep := plainSecond.Y - plainFirst.Y
	zoomedStep := zoomedSecond.Y - zoomedFirst.Y

	if got, want := zoomedStep, plainStep*1.27; math.Abs(got-want) > 0.1 {
		t.Fatalf("zoomed line step = %.2f, want %.2f (plain %.2f)", got, want, plainStep)
	}
}

//nolint:cyclop // This regression checks resolution and repeated layout against one saved style.
func TestBodyCSSZoomDoesNotMutateResolvedBlockDimensions(t *testing.T) {
	t.Parallel()

	root, err := html.Parse(`<html><body><main>Text</main></body></html>`)
	if err != nil {
		t.Fatal(err)
	}
	styles, err := css.Parse(`body { zoom: 1.27; } main { min-height: 100pt; }`)

	if err != nil {
		t.Fatal(err)
	}

	resolved, err := ResolveStyles(t.Context(), root, Options{
		Width: 400, Height: 200, Sheets: []*css.Stylesheet{styles},
	})
	if err != nil {
		t.Fatal(err)
	}

	var main *html.Node
	root.Walk(func(node *html.Node) {
		if node.Name == "main" {
			main = node
		}
	})

	if main == nil {
		t.Fatal("main node missing")
	}

	before := resolved[main]
	beforeValue := *before
	opts := Options{Width: 400, Height: 200, Zoom: 0.8, Sheets: []*css.Stylesheet{styles}}

	if got, want := bodyLayoutZoom(root, resolved, opts.Zoom), 0.8*1.27; !near(got, want) {
		t.Errorf("composed zoom = %.3f, want %.3f", got, want)
	}

	for range 2 {
		result, err := ContextWithStyles(t.Context(), root, opts, resolved)
		if err != nil {
			t.Fatal(err)
		}

		if got, want := textOp(t, result, "Text").Size, beforeValue.FontSize*0.8*1.27; !near(got, want) {
			t.Errorf("reused styles: font size = %.3f, want %.3f", got, want)
		}
	}

	if resolved[main] != before || resolved[main].MinHeight != beforeValue.MinHeight {
		t.Error("body zoom changed the resolved block dimensions")
	}

	if resolved[main].FontSize != beforeValue.FontSize {
		t.Errorf("font-size changed from %.2fpt to %.2fpt", beforeValue.FontSize, resolved[main].FontSize)
	}

	if resolved[main].LineHeightScale != 1 {
		t.Errorf("source style was mutated: line-height scale = %.2f", resolved[main].LineHeightScale)
	}
}

func TestBodyCSSZoomScalesFooterToo(t *testing.T) {
	t.Parallel()

	const source = `<html><body><main><p>Main</p></main><footer><p>Footer</p><p>Next</p></footer></body></html>`
	plain := bodyZoomLineLayout(t, source, "")
	zoomed := bodyZoomLineLayout(t, source, "1.27")

	for _, text := range []string{"Main", "Footer", "Next"} {
		if got, want := textOp(t, zoomed, text).Size, textOp(t, plain, text).Size*1.27; !near(got, want) {
			t.Errorf("%s font size = %.3f, want %.3f", text, got, want)
		}
	}
	plainStep := textOp(t, plain, "Next").Y - textOp(t, plain, "Footer").Y
	zoomedStep := textOp(t, zoomed, "Next").Y - textOp(t, zoomed, "Footer").Y

	if !near(zoomedStep, plainStep*1.27) {
		t.Errorf("footer line step = %.3f, want %.3f", zoomedStep, plainStep*1.27)
	}
}

//nolint:gocognit,cyclop // The regression checks image and box operations across the zoom inputs.
func TestBodyCSSZoomScalesBoxesAndImages(t *testing.T) {
	t.Parallel()

	for _, value := range []string{"127%", "50%"} {
		t.Run(value, func(t *testing.T) {
			t.Parallel()

			root, err := html.Parse(`<html><body><div></div><img src="logo.png" width="80" height="40"></body></html>`)
			if err != nil {
				t.Fatal(err)
			}
			sheet, err := css.Parse(`body { zoom: ` + value + `; margin: 0; }
				div { width: 80px; height: 40px; background: red; }
				img { display: block; }`)

			if err != nil {
				t.Fatal(err)
			}
			data := tinyPNG(80, 40)
			result, err := Layout(root, Options{
				Width: 400, Height: 200, Zoom: 0.8, Background: true,
				Sheets: []*css.Stylesheet{sheet},
				Images: func(string) ([]byte, error) { return data, nil },
			})

			if err != nil {
				t.Fatal(err)
			}
			scale := 1.27

			if value == "50%" {
				scale = 0.5
			}
			wantW, wantH := 80*0.75*0.8*scale, 40*0.75*0.8*scale
			var foundBox, foundImage bool

			for _, operation := range result.Ops {
				switch operation.Kind {
				case OpFillRect:
					if operation.R != 1 || operation.G != 0 || operation.B != 0 {
						continue
					}
					foundBox = true
				case OpImage:
					foundImage = true
				case OpUnknown, OpStrokeRect, OpLine, OpText, OpLinkURI, OpBullet, OpGridRun, OpKindNoop:
					continue
				}

				if !near(operation.W, wantW) || !near(operation.H, wantH) {
					t.Errorf("scaled box/image = %.3fx%.3f, want %.3fx%.3f", operation.W, operation.H, wantW, wantH)
				}
			}

			if !foundBox || !foundImage {
				t.Fatalf("missing paint operations: box=%v image=%v", foundBox, foundImage)
			}
		})
	}
}

func TestBodyLayoutZoomComposesWithCallerZoom(t *testing.T) {
	t.Parallel()

	root, err := html.Parse(`<html><body></body></html>`)
	if err != nil {
		t.Fatal(err)
	}
	body := documentBody(root)
	style := initialStyle()
	style.Zoom = 1.27
	styles := map[*html.Node]*ResolvedStyle{body: &style}

	for _, caller := range []float64{0, 0.8, 1, 1.5} {
		if got, want := bodyLayoutZoom(root, styles, caller), zoomScale(caller)*1.27; !near(got, want) {
			t.Errorf("caller zoom %.2f: got %.3f, want %.3f", caller, got, want)
		}
	}

	if got := bodyLayoutZoom(root, nil, 0.8); got != 0.8 {
		t.Errorf("missing body style changed caller zoom to %.3f", got)
	}
}

func TestCSSZoomValues(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		value string
		want  float64
		ok    bool
	}{
		{name: "number", value: "1.27", want: 1.27, ok: true},
		{name: "percentage", value: "127%", want: 1.27, ok: true},
		{name: "normal", value: "normal", want: 1, ok: true},
		{name: "zero", value: "0"},
		{name: "negative", value: "-1"},
		{name: "invalid", value: "large"},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			style := initialStyle()
			got := applyZoomProps(&style, "zoom", testCase.value, 12, nil, nil, false)

			if got != testCase.ok {
				t.Fatalf("applyZoomProps() = %v, want %v", got, testCase.ok)
			}

			if got && math.Abs(style.Zoom-testCase.want) > 1e-9 {
				t.Errorf("Zoom = %v, want %v", style.Zoom, testCase.want)
			}
		})
	}
}

func bodyZoomLineLayout(t *testing.T, source, zoom string) *Result {
	t.Helper()

	root, err := html.Parse(source)
	if err != nil {
		t.Fatal(err)
	}
	cssText := `p { margin: 0; font-size: 12pt; }`

	if zoom != "" {
		cssText = `body { zoom: ` + zoom + `; } ` + cssText
	}
	styles, err := css.Parse(cssText)

	if err != nil {
		t.Fatal(err)
	}
	res, err := Layout(root, Options{
		Width: 400, Height: 200, Zoom: 0.8, Sheets: []*css.Stylesheet{styles},
	})

	if err != nil {
		t.Fatal(err)
	}

	return res
}

func textOp(t *testing.T, res *Result, text string) Op {
	t.Helper()

	for _, op := range res.Ops {
		if op.Kind == OpText && op.Text == text {
			return op
		}
	}

	t.Fatalf("text operation %q not found", text)

	return Op{}
}
