package convert

import (
	"math"
	"testing"

	"github.com/rrebellion/gowkhtmltopdf/internal/css"
	"github.com/rrebellion/gowkhtmltopdf/internal/settings"
)

func TestNamedPaperPrinterGeometry(t *testing.T) {
	t.Parallel()

	geom, err := newHFGeom(settings.DefaultPdfGlobal())
	if err != nil {
		t.Fatal(err)
	}

	for _, check := range []struct {
		name      string
		got, want float64
	}{
		{"paper width", geom.pageW, 595},
		{"paper height", geom.pageH, 842},
		{"left margin", geom.marginLeft, 28.5},
		{"right margin", geom.marginRight, 28.5},
		{"viewport width", geom.contentW, 537.75},
		{"viewport height", geom.contentH, 784.5},
		{"paint content height", paintOptions(geom).ContentHeight, geom.contentH},
	} {
		if math.Abs(check.got-check.want) > 0.00001 {
			t.Errorf("%s = %.6f, want %.6f", check.name, check.got, check.want)
		}
	}
}

func TestExplicitPaperGeometryKeepsFractionalPoints(t *testing.T) {
	t.Parallel()

	global := settings.DefaultPdfGlobal()
	global.Size.Width, global.Size.Height = 210.123, 297.456
	geom, err := newHFGeom(global)

	if err != nil {
		t.Fatal(err)
	}

	if !closePrintGeometry(geom.pageW, global.Size.Width*mmToPt) ||
		!closePrintGeometry(geom.marginLeft, global.Margin.Left*mmToPt) ||
		!closePrintGeometry(geom.contentW, geom.pageW-geom.marginLeft-geom.marginRight) {
		t.Fatalf("explicit millimeter geometry was rounded: %+v", geom)
	}
}

func TestCSSPaperGeometryKeepsFractionalPoints(t *testing.T) {
	t.Parallel()

	geom, err := newHFGeom(settings.DefaultPdfGlobal())
	if err != nil {
		t.Fatal(err)
	}
	geom = applyCSSPageMargins(geom, []*css.Stylesheet{{
		Page: &css.PageStyle{Size: "200.1pt 300.2pt", Margin: "10.1pt"},
	}})

	if !closePrintGeometry(geom.pageW, 200.1) ||
		!closePrintGeometry(geom.contentW, 179.9) ||
		!closePrintGeometry(geom.contentH, 280) {
		t.Fatalf("authored CSS geometry was rounded: %+v", geom)
	}
}

func closePrintGeometry(a, b float64) bool {
	return math.Abs(a-b) < 0.00001
}

func TestPrinterGeometryOrientationAndRecompute(t *testing.T) {
	t.Parallel()

	global := settings.DefaultPdfGlobal()
	global.Orientation = settings.OrientationLandscape
	geom, err := newHFGeom(global)

	if err != nil {
		t.Fatal(err)
	}

	if geom.pageW != 842 || geom.pageH != 595 ||
		geom.contentW != 784.5 || geom.contentH != 537.75 {
		t.Fatalf("landscape printer geometry: %+v", geom)
	}
	before := geom
	geom.recomputeContent()
	geom = applyCSSPageMargins(geom, nil)

	if geom.contentW != before.contentW || geom.contentH != before.contentH ||
		geom.marginLeft != before.marginLeft || !geom.printerGrid {
		t.Fatal("recomputing geometry changed its printer grid")
	}
}

func TestInvalidCSSPageGeometryKeepsPrinterGrid(t *testing.T) {
	t.Parallel()

	geom, err := newHFGeom(settings.DefaultPdfGlobal())
	if err != nil {
		t.Fatal(err)
	}
	geom = applyCSSPageMargins(geom, []*css.Stylesheet{{
		Page: &css.PageStyle{Size: "bogus", Margin: "bogus"},
	}})

	if !geom.printerGrid || geom.contentW != 537.75 || geom.contentH != 784.5 {
		t.Fatalf("invalid CSS disabled the printer grid: %+v", geom)
	}
}
