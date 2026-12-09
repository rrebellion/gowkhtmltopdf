package layout

import (
	"testing"

	"github.com/rrebellion/gowkhtmltopdf/internal/css"
	"github.com/rrebellion/gowkhtmltopdf/internal/html"
)

//nolint:gocognit,cyclop,funlen // The SVG cases compare layout advance and painted width through shared setup.
func TestInlineSVGBodyZoomKeepsNoViewBoxDrawingSize(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		name, attrs string
		zoomedPaint bool
	}{
		{name: "without-viewbox", attrs: `width="100" height="100"`},
		{name: "with-viewbox", attrs: `width="100" height="100" viewBox="0 0 100 100"`, zoomedPaint: true},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			render := func(zoom string) (*Result, float64) {
				root, err := html.Parse(`<html><body><svg ` + testCase.attrs +
					`><path d="M0 0H100V100H0Z"/></svg><span>marker</span></body></html>`)
				if err != nil {
					t.Fatal(err)
				}
				stylesheet, err := css.Parse("body { margin: 0; zoom: " + zoom + "; }")

				if err != nil {
					t.Fatal(err)
				}
				res, err := Layout(root, Options{Width: 400, Height: 200, Sheets: []*css.Stylesheet{stylesheet}})

				if err != nil {
					t.Fatal(err)
				}
				// Inline replaced items are not retained in the block-box tree.
				// The following text exposes the space the SVG occupies.
				for _, op := range res.Ops {
					if op.Kind == OpText && op.Text == "marker" {
						return res, op.X
					}
				}

				t.Fatal("text following inline SVG missing")

				return nil, 0
			}
			imageWidth := func(res *Result) float64 {
				for _, op := range res.Ops {
					if op.Kind == OpImage {
						return op.W
					}
				}

				t.Fatal("inline SVG image operation missing")

				return 0
			}

			plain, plainBoxW := render("1")
			zoomed, zoomedBoxW := render("1.27")

			if !near(zoomedBoxW, plainBoxW*1.27) {
				t.Errorf("zoomed SVG box width=%.3f, want %.3f", zoomedBoxW, plainBoxW*1.27)
			}
			wantPaintW := imageWidth(plain)

			if testCase.zoomedPaint {
				wantPaintW *= 1.27
			}

			if got := imageWidth(zoomed); !near(got, wantPaintW) {
				t.Errorf("zoomed SVG paint width=%.3f, want %.3f", got, wantPaintW)
			}
		})
	}
}
