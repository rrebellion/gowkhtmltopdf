package fixturetests

import (
	"strings"
	"testing"

	"github.com/rrebellion/gowkhtmltopdf/internal/pdf"
)

func TestPageOpsDiffRejectsBaselineDrift(t *testing.T) {
	t.Parallel()

	committed := &pdf.PageOps{Texts: []pdf.TextRun{{Text: "anchor", Y: 700}}}

	for _, shift := range []float64{0.51, 3.308, 4.188, 4.485} {
		fresh := &pdf.PageOps{Texts: []pdf.TextRun{{Text: "anchor", Y: 700 + shift}}}

		diffs := pageOpsDiff(committed, fresh)
		if len(diffs) != 1 || !strings.HasPrefix(diffs[0], "text[0] y:") {
			t.Errorf("baseline shift %g: differences = %v, want one Y mismatch", shift, diffs)
		}
	}
}

func TestPageOpsDiffRejectsPaperGeometryDrift(t *testing.T) {
	t.Parallel()

	committed := &pdf.PageOps{Pages: 1, MediaBoxes: [][4]float64{{0, 0, 595, 842}}}
	fresh := &pdf.PageOps{Pages: 1, MediaBoxes: [][4]float64{{0, 0, 595.28, 841.89}}}

	diffs := pageOpsDiff(committed, fresh)
	if len(diffs) != 2 {
		t.Fatalf("paper differences = %v, want width and height mismatches", diffs)
	}
}
