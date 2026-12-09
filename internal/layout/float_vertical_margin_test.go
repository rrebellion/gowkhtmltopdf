package layout

import (
	"fmt"
	"math"
	"testing"

	"github.com/rrebellion/gowkhtmltopdf/internal/css"
	"github.com/rrebellion/gowkhtmltopdf/internal/html"
)

//nolint:gocognit,cyclop,funlen // Check float margin geometry and painted enclosure in one regression.
func TestFloatVerticalMarginsPositionAndEnclosure(t *testing.T) {
	t.Parallel()

	for _, side := range []string{"left", "right"} {
		for _, testCase := range []struct {
			name, top, bottom, bodyZoom string
			topPt, bottomPt, bodyScale  float64
		}{
			{"positive", "12pt", "7pt", "1", 12, 7, 1},
			{"negative", "-4pt", "-3pt", "1", -4, -3, 1},
			{"rem-with-body-zoom", "1rem", "7pt", "1.27", 12 / 1.27, 7, 1.27},
		} {
			t.Run(side+"/"+testCase.name, func(t *testing.T) {
				t.Parallel()

				root, err := html.Parse(`<html><body>
					<div id="frame"><div id="one" class="floated"></div><div id="two" class="floated"></div></div>
					<div id="after"></div></body></html>`)
				if err != nil {
					t.Fatal(err)
				}
				style := sheet(t, fmt.Sprintf(`
					body { margin: 0; zoom: %s; }
					#frame { overflow: hidden; width: 100pt; }
					.floated { float: %s; width: 80pt; height: 20pt;
						margin-top: %s; margin-bottom: %s; background: red; }
					#after { height: 1pt; }
				`, testCase.bodyZoom, side, testCase.top, testCase.bottom))
				result, err := Layout(root, Options{
					Width: 400, Height: 800, Zoom: 0.8, Background: true, Sheets: []*css.Stylesheet{style},
				})

				if err != nil {
					t.Fatal(err)
				}
				frame := findBoxByID(result.root, "frame")
				one := findBoxByID(result.root, "one")
				two := findBoxByID(result.root, "two")
				after := findBoxByID(result.root, "after")

				if frame == nil || one == nil || two == nil || after == nil {
					t.Fatal("expected float and flow boxes not found")
				}
				scale := 0.8 * testCase.bodyScale
				top, bottom, height := testCase.topPt*scale, testCase.bottomPt*scale, 20*scale
				marginHeight := top + height + bottom

				if !near(one.y-frame.y, top) {
					t.Errorf("first float offset = %.3f, want %.3f", one.y-frame.y, top)
				}

				if !near(two.y-frame.y, marginHeight+top) {
					t.Errorf("stacked float offset = %.3f, want %.3f", two.y-frame.y, marginHeight+top)
				}

				if !near(one.height, height) || !near(two.height, height) {
					t.Error("vertical margins changed float border-box heights")
				}

				if !near(frame.height, 2*marginHeight) || !near(after.y-frame.y, 2*marginHeight) {
					t.Errorf("enclosure/following block = %.3f/%.3f, want %.3f",
						frame.height, after.y-frame.y, 2*marginHeight)
				}
				fills := 0
				floatBoxes := []*box{one, two}
				operations := result.Ops

				for _, operation := range operations {
					if operation.Kind != OpFillRect || operation.R != 1 || operation.G != 0 || operation.B != 0 {
						continue
					}
					matched := false

					for _, floatBox := range floatBoxes {
						// overflow:hidden clips paint, not the float's box.
						top := math.Max(floatBox.y, frame.y)
						bottom := math.Min(floatBox.y+height, frame.y+frame.height)

						if near(operation.X, floatBox.x) && near(operation.Y, top) && near(operation.H, bottom-top) {
							matched = true

							break
						}
					}

					fills++

					if !matched {
						t.Errorf("float background does not match its clipped border box: y=%.3f h=%.3f", operation.Y, operation.H)
					}
				}

				if fills != 2 {
					t.Errorf("float backgrounds = %d, want 2", fills)
				}
			})
		}
	}
}
