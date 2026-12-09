package fixturetests

import "testing"

// TestOutputFixture10TableColspan checks the full-width colspan headers, the
// nested-table text, and the optional-items table against a fresh conversion.
//
// Historical measurements from scripts/inspect_pdf_ops.py (PyMuPDF 1.27.1).
// Numeric assertions below supersede this capture after print-layout changes:
//
//	title    "Quotation Q-2024-081" #1a3d6d at (28.346, 799.343), 15pt bold
//	header   "Position summary" #1a3d6d at (33.846, 760.223), 9pt bold
//	nested   "Wall mount kit" #222222 at (79.933, 680.723), 9pt regular
//	optional "Optional line items" #1a3d6d at (33.846, 612.823), 9pt bold
//	colspan  #e8eef5 at (28.346, 753.944), 538.587x18.800
//	optional fill #e8eef5 at (28.346, 606.544), 538.587x18.800
//	rule     #999999, 1pt, (28.346, 772.744) to (71.433, 772.744)
//	1 page, A4, 39 text runs, 345 strokes, 7 fills, no images
func TestOutputFixture10TableColspan(t *testing.T) {
	committed := readCommittedOps(t, "fixture-10-table-colspan.pdf")
	fresh := freshOps(t, "fixture-10-table-colspan.html")

	assertPageOpsMatch(t, committed, fresh)

	headingBlue := [3]float64{26.0 / 255, 61.0 / 255, 109.0 / 255}
	bodyColor := [3]float64{34.0 / 255, 34.0 / 255, 34.0 / 255}
	tableFill := [3]float64{232.0 / 255, 238.0 / 255, 245.0 / 255}
	border := [3]float64{153.0 / 255, 153.0 / 255, 153.0 / 255}

	assertOpsTextRun(t, committed, 1, "Quotation Q-2024-081", 28.346, 803.926, 12, "LiberationSans-Bold", headingBlue)
	assertOpsTextRun(t, committed, 1, "Position summary", 32.746, 775.773, 7.2, "LiberationSans-Bold", headingBlue)
	assertOpsTextRun(t, committed, 1, "Wall mount kit", 78.32, 722.229, 7.2, "LiberationSans-Regular", bodyColor)
	assertOpsTextRun(t, committed, 1, "Optional line items", 32.9, 662.529, 7.2, "LiberationSans-Bold", headingBlue)

	assertOpsFillRect(t, committed, 1, 28.5, 772.1, 537.75, 12.6, tableFill)
	assertOpsFillRect(t, committed, 1, 28.5, 658.4, 537.75, 12.6, tableFill)
	assertOpsStrokeSegment(t, committed, 1, 28.5, 772.1, 71.52, 772.1, border, 0.6)

	if committed.Pages != 1 || len(committed.MediaBoxes) != 1 {
		t.Errorf("pages = %d, mediaboxes = %d, want 1", committed.Pages, len(committed.MediaBoxes))
	}

	if len(committed.Texts) != 41 {
		t.Errorf("text runs = %d, want 41", len(committed.Texts))
	}

	if len(committed.Strokes) != 527 {
		t.Errorf("strokes = %d, want 527", len(committed.Strokes))
	}

	if len(committed.Fills) != 9 {
		t.Errorf("fills = %d, want 9", len(committed.Fills))
	}

	if len(committed.Images) != 0 {
		t.Errorf("images = %d, want 0", len(committed.Images))
	}
}
