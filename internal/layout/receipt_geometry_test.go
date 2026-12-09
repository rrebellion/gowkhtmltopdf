package layout

import (
	"fmt"
	"testing"
)

//nolint:cyclop // Matrix covers max-width and margin interactions at several zoom factors.
func TestReceiptAutoMarginsAfterMaxWidth(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name   string
		parent float64
		style  string
		x, w   float64
	}{
		{"content-box", 500, "max-width:200pt;padding:10pt;margin:0 auto", 140, 220},
		{"border-box", 500, "box-sizing:border-box;max-width:200pt;padding:10pt;margin:0 auto", 150, 200},
		{"narrow-parent", 150, "max-width:200pt;padding:10pt;margin:0 auto", 0, 150},
		{"left-auto", 500, "max-width:200pt;margin-left:auto;margin-right:20pt", 280, 200},
		{"right-auto", 500, "max-width:200pt;margin-left:20pt;margin-right:auto", 20, 200},
		{"percentage-max", 500, "max-width:50%;margin:0 auto", 125, 250},
		{"unconstrained-auto", 500, "margin:0 auto", 0, 500},
		{"definite-width", 500, "width:200pt;margin:0 auto", 150, 200},
		{"min-width-overflow", 150, "min-width:200pt;margin:0 auto", 0, 200},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			for _, zoom := range []float64{0.8, 1, 2} {
				t.Run(fmt.Sprintf("zoom-%g", zoom), func(t *testing.T) {
					t.Parallel()

					cssSheet := sheet(t, fmt.Sprintf(`
body { margin:0 }
.parent { width:%gpt }
.card { %s; height:20pt; background:#f00 }
`, testCase.parent, testCase.style))
					res := layoutHTMLZoom(
						t, `<html><body><div class="parent"><div class="card"></div></div></body></html>`,
						zoom, cssSheet,
					)

					var found bool

					for _, operation := range res.Ops {
						if operation.Kind != OpFillRect || operation.R != 1 || operation.G != 0 || operation.B != 0 {
							continue
						}
						found = true

						if !near(operation.X, testCase.x*zoom) || !near(operation.W, testCase.w*zoom) {
							t.Fatalf("card x/width = %.3f/%.3f, want %.3f/%.3f",
								operation.X, operation.W, testCase.x*zoom, testCase.w*zoom)
						}
					}

					if !found {
						t.Fatal("missing card background")
					}
				})
			}
		})
	}
}

//nolint:gocognit,cyclop // Verify physical rule thickness and following-flow position together.
func TestReceiptHRUsesPointWidth(t *testing.T) {
	t.Parallel()

	for _, width := range []string{"1px", "0.75pt"} {
		t.Run(width, func(t *testing.T) {
			t.Parallel()

			for _, zoom := range []float64{0.8, 1, 2} {
				t.Run(fmt.Sprintf("zoom-%g", zoom), func(t *testing.T) {
					t.Parallel()

					cssSheet := sheet(t, fmt.Sprintf(`
body { margin:0 }
hr { border:none; border-top:%s solid #f00; margin:0 }
.next { height:10pt; background:#00f }
`, width))
					res := layoutHTMLZoom(t, `<html><body><hr><div class="next"></div></body></html>`, zoom, cssSheet)
					var rule, next *Op

					for i := range res.Ops {
						operation := &res.Ops[i]
						if operation.Kind == OpFillRect && operation.R == 1 && operation.G == 0 && operation.B == 0 {
							rule = operation
						}

						if operation.Kind == OpFillRect && operation.R == 0 && operation.G == 0 && operation.B == 1 {
							next = operation
						}
					}

					if rule == nil || next == nil {
						t.Fatal("missing rule or following background")
					}
					want := 0.75 * zoom

					if !near(rule.H, want) || !near(next.Y, rule.Y+want) {
						t.Fatalf("rule height / next top = %.3f/%.3f, want %.3f/%.3f", rule.H, next.Y, want, rule.Y+want)
					}
				})
			}
		})
	}
}

//nolint:gocognit,cyclop // The matrix checks radius forms and compares fill and stroke geometry.
func TestReceiptRadiusScalesWithZoom(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		style string
		rx    float64
		ry    float64
	}{
		{"block", "display:block;width:100pt;height:40pt;border-radius:12px", 9, 9},
		{"inline", "display:inline;font-size:20pt;line-height:2;padding:4pt;border-radius:12px", 9, 9},
		{"inline-block", "display:inline-block;width:100pt;height:40pt;border-radius:12px", 9, 9},
		{"elliptical", "display:block;width:100pt;height:40pt;border-radius:12px / 8px", 9, 6},
		{"percentage", "display:block;width:100pt;height:40pt;border-radius:50%", 50, 20},
		{"overlap", "display:block;width:100pt;height:40pt;border-radius:100pt", 20, 20},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			for _, zoom := range []float64{0.8, 1, 2} {
				t.Run(fmt.Sprintf("zoom-%g", zoom), func(t *testing.T) {
					t.Parallel()

					cssSheet := sheet(t, `body { margin:0 } .card { background:#f00;border:1pt solid #00f;`+testCase.style+` }`)
					res := layoutHTMLZoom(t, `<html><body><span class="card">receipt</span></body></html>`, zoom, cssSheet)
					var fillFound, strokeFound bool

					for _, operation := range res.Ops {
						fill := operation.Kind == OpFillRect && operation.R == 1 && operation.G == 0 && operation.B == 0
						stroke := operation.Kind == OpStrokeRect && operation.R == 0 && operation.G == 0 && operation.B == 1

						if !fill && !stroke {
							continue
						}
						fillFound = fillFound || fill
						strokeFound = strokeFound || stroke
						wantX, wantY := testCase.rx*zoom, testCase.ry*zoom

						if testCase.name == "percentage" {
							wantX, wantY = operation.W/2, operation.H/2
						}

						if testCase.name == "overlap" {
							wantX, wantY = operation.H/2, operation.H/2
						}
						radiiY := opRadiiY(&operation)

						if !near(operation.RadiusTopLeft, wantX) || !near(radiiY[0], wantY) {
							t.Fatalf("radii = %.3f/%.3f, want %.3f/%.3f (kind %v)",
								operation.RadiusTopLeft, radiiY[0], wantX, wantY, operation.Kind)
						}
					}

					if !fillFound || !strokeFound {
						t.Fatalf("missing rounded fill/stroke: %v/%v", fillFound, strokeFound)
					}
				})
			}
		})
	}
}

//nolint:cyclop // Keep the receipt print geometry and all three painted parts in one regression.
func TestReceiptCardGeometryAtPrintZoom(t *testing.T) {
	t.Parallel()

	cssSheet := sheet(t, `
body { margin:0 }
.frame { background:#f5f6f8;min-height:100vh;padding:32px 12px }
.card { max-width:460px;margin:0 auto;background:#fff;border-radius:12px;padding:24px;line-height:1.35 }
hr { border:none;border-top:1px solid #dfe3e8;margin:12px 0 }
`)
	res := layoutHTMLZoom(t, `<html><body><div class="frame"><div class="card">
<h2>Receipt</h2><hr><div>Total</div><hr><div>Customer</div>
</div></div></body></html>`, 0.8, cssSheet)
	var frame, card *Op
	var rules int

	for i := range res.Ops {
		operation := &res.Ops[i]
		if operation.Kind != OpFillRect {
			continue
		}

		switch {
		case near(operation.R, 245.0/255) && near(operation.G, 246.0/255):
			frame = operation
		case operation.R == 1 && operation.G == 1 && operation.B == 1:
			card = operation
		case near(operation.R, 223.0/255) && near(operation.G, 227.0/255):
			rules++

			if !near(operation.H, 0.6) || !near(operation.W, 276) {
				t.Fatalf("rule size = %.3f/%.3f, want 276/0.6", operation.W, operation.H)
			}
		}
	}

	if frame == nil || card == nil || rules != 2 {
		t.Fatalf("missing frame/card/rules: %v/%v/%d", frame != nil, card != nil, rules)
	}

	if !near(card.W, 304.8) || !near(card.X+card.W/2, frame.X+frame.W/2) {
		t.Fatalf("card x/width = %.3f/%.3f, frame x/width = %.3f/%.3f", card.X, card.W, frame.X, frame.W)
	}

	if !near(card.Radius, 7.2) || !near(card.Y-frame.Y, 19.2) {
		t.Fatalf("card radius / top padding = %.3f/%.3f, want 7.2/19.2", card.Radius, card.Y-frame.Y)
	}
	// Keep modern vh support: the frame remains viewport-sized, not fitted to
	// the short card as in the old WebKit reference.
	if frame.H < 800*0.8 || frame.Y+frame.H <= card.Y+card.H+19.2 {
		t.Fatalf("100vh frame unexpectedly fits the card: frame height %.3f, card height %.3f", frame.H, card.H)
	}
}
