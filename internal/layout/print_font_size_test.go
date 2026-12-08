package layout

import (
	"context"
	"math"
	"testing"

	"github.com/rrebellion/gowkhtmltopdf/internal/pdf"
)

func TestPrintFontSizeRoundsBeforeZoom(t *testing.T) {
	t.Parallel()

	faces, err := pdf.LoadDefaultFaces()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, media string
		face        *pdf.Font
		want        float64
	}{
		{"print sans", "print", faces.Regular, 6},
		{"print bold", "print", faces.Bold, 6},
		{"screen sans", "screen", faces.Regular, 5.76},
		{"unspecified media", "", faces.Regular, 5.76},
		{"other face", "print", &pdf.Font{}, 5.76},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := newEngine(context.Background(), Options{Media: tc.media, Zoom: 0.8}, faces, tc.face, nil, nil, nil)
			style := &ResolvedStyle{FontSize: 7.2}
			if got := e.printFontSize(usedFontSize(style, tc.face), tc.face) * e.scale; math.Abs(got-tc.want) > 1e-9 {
				t.Errorf("text font size %.6fpt, want %.6fpt", got, tc.want)
			}
			if style.FontSize != 7.2 {
				t.Fatal("print sizing mutated the caller's resolved style")
			}
		})
	}
}

func TestPrintFontMetricsAndWidthsUseSameSize(t *testing.T) {
	t.Parallel()

	faces, err := pdf.LoadDefaultFaces()
	if err != nil {
		t.Fatal(err)
	}
	e := newEngine(context.Background(), Options{Media: "print", Zoom: 0.8}, faces, faces.Regular, nil, nil, nil)
	style := &ResolvedStyle{FontFamily: []string{"sans-serif"}, FontWeight: 400, FontSize: 7.2}
	ascent, descent := e.inlineFontMetrics("01.01.2000", style)
	if math.Abs(ascent+descent-6) > 1e-9 || math.Abs(e.lineHeightOf(style)*e.scale-6) > 1e-9 {
		t.Fatalf("normal line metrics disagree with the 6pt paint size: ascent %.6f descent %.6f", ascent, descent)
	}
	want := faces.Regular.AdvanceInPoints('7', 6)
	if got := e.measureTextFace("7", style); math.Abs(got-want) > 1e-9 {
		t.Errorf("text width %.6f, want %.6f", got, want)
	}
	if got := e.measureRuneFace('7', style); math.Abs(got-want) > 1e-9 {
		t.Errorf("rune width %.6f, want %.6f", got, want)
	}
	if got := e.textFontSize(style); math.Abs(got-6) > 1e-9 {
		t.Errorf("paint size %.6f, want 6", got)
	}
	if style.FontSize != 7.2 {
		t.Fatal("print sizing changed the computed CSS font size")
	}
}
