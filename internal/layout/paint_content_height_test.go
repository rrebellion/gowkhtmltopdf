package layout

import (
	"errors"
	"math"
	"testing"

	"github.com/rrebellion/gowkhtmltopdf/internal/css"
	"github.com/rrebellion/gowkhtmltopdf/internal/pdf"
)

func TestPaintUsesLayoutContentHeight(t *testing.T) {
	t.Parallel()

	const contentH = 784.5
	styles := sheet(t, `body { margin:0 }
		.mc { column-count:2; column-gap:12pt }
		.mc p { margin:0; line-height:12pt }`)
	res, err := Layout(mustParse(t, `<body><div class="mc"><p>alpha</p><p>beta</p></div></body>`), Options{
		Width: 537.75, Height: contentH, Sheets: []*css.Stylesheet{styles},
	})

	if err != nil {
		t.Fatal(err)
	}

	if !near(res.pageSnapHeight, contentH) {
		t.Fatalf("column snap height = %g, want %g", res.pageSnapHeight, contentH)
	}

	doc := pdf.NewDocument()
	if err := Paint(doc, res, PaintOptions{
		PageWidth: 595, PageHeight: 842, MarginTop: 28.5, MarginBottom: 28.5,
		MarginLeft: 28.5, MarginRight: 28.5, ContentHeight: contentH,
	}); err != nil {
		t.Fatalf("paint rejected the rounded layout height: %v", err)
	}

	if doc.PageCount() != 1 {
		t.Fatalf("pages = %d, want 1", doc.PageCount())
	}
}

func TestPaintRejectsInvalidContentHeight(t *testing.T) {
	t.Parallel()

	for _, height := range []float64{-1, math.NaN(), math.Inf(1), math.Inf(-1)} {
		opts := PaintOptions{PageWidth: 595, PageHeight: 842, ContentHeight: height}
		if err := opts.validate(); !errors.Is(err, errInvalidContentHeight) {
			t.Errorf("content height %g: error = %v, want errInvalidContentHeight", height, err)
		}
	}
}
