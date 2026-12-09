package fixturetests

import "testing"

// TestOutputFixture02TableHeavyInvoice checks the table-heavy committed sample
// against a fresh conversion: text, cell borders, alternating fills, and page
// geometry must stay in the same places with the same colors.
//
// Historical measurements from scripts/inspect_pdf_ops.py (PyMuPDF 1.27.1).
// Numeric assertions below supersede this capture after print-layout changes:
//
//	title   "Order 2024-0055 - Consolidated Line Items" #111111 at (34.346, 783.558), 13.5pt bold
//	item    "Hex nut M10 (zinc)" #111111 at (81.973, 557.513), 9pt regular
//	section "Payment terms" #1a3d6d at (34.346, 395.720), 11pt bold
//	header  #e8eef5 at (34.346, 701.634), 42.127x18.800
//	stripe  #f4f6f8 at (34.346, 664.034), 42.127x18.800
//	rule    #999999, 1pt, (34.346, 720.434) to (76.473, 720.434)
//	1 page, A4 595.28 x 841.89, 101 text runs, 214 strokes, 48 fills, no images
func TestOutputFixture02TableHeavyInvoice(t *testing.T) {
	committed := readCommittedOps(t, "fixture-02-table-heavy-invoice.pdf")
	fresh := freshOps(t, "fixture-02-table-heavy-invoice.html")

	assertPageOpsMatch(t, committed, fresh)

	ink := [3]float64{17.0 / 255, 17.0 / 255, 17.0 / 255}
	headingBlue := [3]float64{26.0 / 255, 61.0 / 255, 109.0 / 255}
	headerFill := [3]float64{232.0 / 255, 238.0 / 255, 245.0 / 255}
	stripeFill := [3]float64{244.0 / 255, 246.0 / 255, 248.0 / 255}
	borderGray := [3]float64{153.0 / 255, 153.0 / 255, 153.0 / 255}

	assertOpsTextRun(
		t,
		committed,
		1,
		"Order 2024-0055 - Consolidated Line Items",
		33.3,
		804.844,
		10.8,
		"LiberationSans-Bold",
		ink,
	)
	assertOpsTextRun(t, committed, 1, "Hex nut M10 (zinc)", 79.952, 648.865, 7.2, "LiberationSans-Regular", ink)
	assertOpsTextRun(t, committed, 1, "Payment terms", 33.3, 526.083, 8.8, "LiberationSans-Bold", headingBlue)

	assertOpsFillRect(t, committed, 1, 33.3, 745.536, 42.252, 12.6, headerFill)
	assertOpsFillRect(t, committed, 1, 33.3, 695.136, 42.252, 12.6, stripeFill)
	assertOpsStrokeSegment(t, committed, 1, 33.3, 732.936, 75.552, 732.936, borderGray, 0.6)

	if committed.Pages != 1 {
		t.Errorf("pages = %d, want 1", committed.Pages)
	}

	if len(committed.Texts) != 103 {
		t.Errorf("text runs = %d, want 103", len(committed.Texts))
	}

	if len(committed.Strokes) != 223 {
		t.Errorf("strokes = %d, want 223", len(committed.Strokes))
	}

	if len(committed.Fills) != 48 {
		t.Errorf("fills = %d, want 48", len(committed.Fills))
	}

	if len(committed.MediaBoxes) != 1 || !opsBoxClose(committed.MediaBoxes[0], [4]float64{0, 0, 595, 842}) {
		t.Errorf("mediaboxes = %v, want [[0 0 595 842]]", committed.MediaBoxes)
	}

	if len(committed.Images) != 0 {
		t.Errorf("images = %d, want 0", len(committed.Images))
	}
}
