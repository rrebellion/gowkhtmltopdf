package layout

import (
	"fmt"
	"testing"

	"github.com/rrebellion/gowkhtmltopdf/internal/css"
)

func TestPrintAbsoluteBottomUsesFlowDocumentHeight(t *testing.T) {
	t.Parallel()

	for _, zoom := range []float64{0.8, 1, 2} {
		for _, height := range []float64{300, 500} {
			t.Run(fmt.Sprintf("height=%g/zoom=%g", height, zoom), func(t *testing.T) {
				t.Parallel()

				source := `<html><body><div class="flow"></div>
<div class="absolute">absolute</div><div class="fixed">fixed</div></body></html>`
				res, err := Layout(mustParse(t, source), Options{
					Width: 500, Height: 900, Media: "print", Zoom: zoom,
					Sheets: []*css.Stylesheet{sheet(t, fmt.Sprintf(`
html,body{margin:0;padding:0}
.flow{height:%gpt}
.absolute,.fixed{left:0;bottom:10pt;width:100pt;height:20pt}
.absolute{position:absolute}
.fixed{position:fixed}`, height))},
				})

				if err != nil {
					t.Fatal(err)
				}
				absolute := findBoxByClass(t, res, "absolute")
				fixed := findBoxByClass(t, res, "fixed")

				if want := (height - 30) * zoom; !near(absolute.y, want) {
					t.Fatalf("absolute y=%g, want document-relative %g", absolute.y, want)
				}

				if want := 900 - 30*zoom; !near(fixed.y, want) {
					t.Fatalf("fixed y=%g, want viewport-relative %g", fixed.y, want)
				}

				if !near(res.root.height, height*zoom) {
					t.Fatalf("out-of-flow content changed document height to %g", res.root.height)
				}
			})
		}
	}
}

func TestPrintFixedBottomUsesScaledViewportHeight(t *testing.T) {
	t.Parallel()

	for _, zoom := range []float64{0.8, 1, 2} {
		t.Run(fmt.Sprintf("zoom=%g", zoom), func(t *testing.T) {
			t.Parallel()

			res, err := Layout(mustParse(t, `<html><body><div class="fixed">fixed</div></body></html>`), Options{
				Width: 500, Height: 600, Media: "print", Zoom: zoom,
				Sheets: []*css.Stylesheet{sheet(t, `
html,body{margin:0;padding:0;height:297mm}
.fixed{position:fixed;left:0;bottom:-195px;width:100pt;height:20pt}`)},
			})
			if err != nil {
				t.Fatal(err)
			}
			fixed := findBoxByClass(t, res, "fixed")
			viewportH := 297 * 72 / 25.4 * zoom

			if viewportH < 600 {
				viewportH = 600
			}
			want := viewportH - (20-195*0.75)*zoom

			if !near(fixed.y, want) {
				t.Fatalf("fixed y=%g, want %g from scaled viewport height and CSS bottom", fixed.y, want)
			}
		})
	}
}

func TestPrintAbsoluteBottomUsesPositionedAncestor(t *testing.T) {
	t.Parallel()

	res, err := Layout(mustParse(t, `<html><body><div class="parent">
<div class="child">stamp</div></div></body></html>`), Options{
		Width: 500, Height: 800, Media: "print",
		Sheets: []*css.Stylesheet{sheet(t, `
html,body{margin:0;padding:0}
.parent{position:relative;margin-top:40pt;height:200pt}
.child{position:absolute;bottom:10pt;height:20pt;width:100pt}`)},
	})
	if err != nil {
		t.Fatal(err)
	}
	parent := findBoxByClass(t, res, "parent")
	child := findBoxByClass(t, res, "child")

	if want := parent.y + parent.height - 30; !near(child.y, want) {
		t.Fatalf("child y=%g, want positioned-parent y=%g", child.y, want)
	}
}

func TestAbsoluteBottomResolvesAgainstDefiniteZeroHeight(t *testing.T) {
	t.Parallel()

	eng := engine{scale: 1}
	style := initialStyle()
	style.TopAuto = true
	style.BottomAuto = false
	style.Bottom = 10
	boxNode := &box{height: 20}

	if got := eng.resolveAbsY(style, boxNode, 40, false, 0); !near(got, 10) {
		t.Fatalf("zero-height containing block: y=%g, want 40-20-10=10", got)
	}
}
