package layout

import (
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

	for _, testCase := range []struct {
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
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			engine := newEngine(t.Context(), Options{Media: testCase.media, Zoom: 0.8}, faces, testCase.face, nil, nil, nil)
			style := &ResolvedStyle{FontSize: 7.2}

			got := engine.printFontSize(usedFontSize(style, testCase.face), testCase.face) * engine.scale

			if math.Abs(got-testCase.want) > 1e-9 {
				t.Errorf("text font size %.6fpt, want %.6fpt", got, testCase.want)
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
	engine := newEngine(t.Context(), Options{Media: "print", Zoom: 0.8}, faces, faces.Regular, nil, nil, nil)
	style := &ResolvedStyle{FontFamily: []string{"sans-serif"}, FontWeight: 400, FontSize: 7.2}
	ascent, descent := engine.inlineFontMetrics("01.01.2000", style)

	if math.Abs(ascent+descent-6) > 1e-9 || math.Abs(engine.lineHeightOf(style)*engine.scale-6) > 1e-9 {
		t.Fatalf("normal line metrics disagree with the 6pt paint size: ascent %.6f descent %.6f", ascent, descent)
	}
	want := faces.Regular.AdvanceInPoints('7', 6)

	if got := engine.measureTextFace("7", style); math.Abs(got-want) > 1e-9 {
		t.Errorf("text width %.6f, want %.6f", got, want)
	}

	if got := engine.measureRuneFace('7', style); math.Abs(got-want) > 1e-9 {
		t.Errorf("rune width %.6f, want %.6f", got, want)
	}

	if got := engine.textFontSize(style); math.Abs(got-6) > 1e-9 {
		t.Errorf("paint size %.6f, want 6", got)
	}

	if style.FontSize != 7.2 {
		t.Fatal("print sizing changed the computed CSS font size")
	}
}
