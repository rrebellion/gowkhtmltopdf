package fixturetests

import "testing"

// TestOutputFixture16InvoiceWithCSS checks the invoice letterhead, line-item
// table header, and the footer block after the table.
//
// Historical measurements from scripts/inspect_pdf_ops.py (PyMuPDF 1.27.1).
// Numeric assertions below supersede this capture after print-layout changes:
//
//	title page 1, "Nordwind Industries GmbH" #1a3d6d at (28.346, 797.450), 17pt bold
//	line-item header fill page 1, #1a3d6d at (28.346, 642.644), 32.315x18.800
//	footer page 2, "Payment terms: net 30 days from issue date. Late payment
//	interest: 2 % per month. Please quote the invoice number with every payment.
//	Goods" #666666 at (28.346, 792.470), 8pt regular
//	footer rule page 2, #aab7c4, 0.75pt, (28.721, 813.169) to (566.559, 813.169)
//	2 pages, A4, 175 text runs, 333 strokes, 78 fills, no images
func TestOutputFixture16InvoiceWithCSS(t *testing.T) {
	committed := readCommittedOps(t, "fixture-16-invoice-with-css.pdf")
	fresh := freshOps(t, "fixture-16-invoice-with-css.html")

	assertPageOpsMatch(t, committed, fresh)

	headingBlue := [3]float64{26.0 / 255, 61.0 / 255, 109.0 / 255}
	white := [3]float64{1, 1, 1}
	footerColor := [3]float64{102.0 / 255, 102.0 / 255, 102.0 / 255}
	border := [3]float64{170.0 / 255, 183.0 / 255, 196.0 / 255}

	assertOpsTextRun(
		t,
		committed,
		1,
		"Nordwind Industries GmbH",
		28.346,
		802.643,
		13.6,
		"LiberationSans-Bold",
		headingBlue,
	)
	assertOpsTextRun(t, committed, 1, "#", 32.746, 694.573, 7.2, "LiberationSans-Bold", white)
	assertOpsTextRun(t, committed, 1,
		"Payment terms: net 30 days from issue date. Late payment interest: 2 % per month. "+
			"Please quote the invoice number with every payment. Goods",
		28.346, 277.614, 6.4, "LiberationSans-Regular", footerColor)
	assertOpsFillRect(t, committed, 1, 28.5, 690.9, 32.265, 12.6, headingBlue)
	assertOpsStrokeSegment(t, committed, 1,
		28.8, 318.2, 565.95, 318.2, border, 0.6)

	if committed.Pages != 1 || len(committed.MediaBoxes) != 1 {
		t.Errorf("pages = %d, mediaboxes = %d, want 1 page and 1 mediabox",
			committed.Pages, len(committed.MediaBoxes))
	}

	if len(committed.Texts) != 170 {
		t.Errorf("text runs = %d, want 170", len(committed.Texts))
	}

	if len(committed.Strokes) != 333 {
		t.Errorf("strokes = %d, want 333", len(committed.Strokes))
	}

	if len(committed.Fills) != 78 {
		t.Errorf("fills = %d, want 78", len(committed.Fills))
	}

	if len(committed.Images) != 0 {
		t.Errorf("images = %d, want 0", len(committed.Images))
	}
}
