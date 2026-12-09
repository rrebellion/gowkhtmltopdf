package fixturetests

import "testing"

// TestOutputFixture22FloatInvoiceChrome checks the floated letterhead, badge,
// and bordered payment note in the one-page A4 sample.
// Numeric pins refreshed from the regenerated PDF using pdf.ParsePageOps.
func TestOutputFixture22FloatInvoiceChrome(t *testing.T) {
	committed := readCommittedOps(t, "fixture-22-float-invoice-chrome.pdf")
	fresh := freshOps(t, "fixture-22-float-invoice-chrome.html")

	assertPageOpsMatch(t, committed, fresh)

	blue := [3]float64{26.0 / 255, 61.0 / 255, 109.0 / 255}

	assertOpsTextRun(t, committed, 1, "ACME", 52.79, 796.37, 8, "LiberationSans-Regular", [3]float64{1, 1, 1})
	assertOpsTextRun(t, committed, 1, "INV-22-0042", 516.355, 806.447, 8.8, "LiberationSans-Bold", blue)
	assertOpsTextRun(t, committed, 1, "OPEN", 173.634, 762.814, 6.4, "LiberationSans-Regular", blue)
	assertOpsFillRect(t, committed, 1, 28.346, 784.744, 72, 28.8, blue)
	assertOpsTextRun(
		t,
		committed,
		1,
		"Payment terms: Net 30. Float chrome + inline-block badge + border-box note.",
		35.7,
		691.288,
		8,
		"LiberationSans-Regular",
		[3]float64{34.0 / 255,
			34.0 / 255,
			34.0 / 255},
	)

	assertFixtureOpsShape(t, committed, 1, 19, 40, 6, 0, [4]float64{0, 0, 595, 842})
}
