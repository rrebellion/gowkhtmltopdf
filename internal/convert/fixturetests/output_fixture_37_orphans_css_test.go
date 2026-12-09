package fixturetests

import "testing"

// TestOutputFixture37OrphansCSS checks the CSS keep block and the final
// forced continuation marker across the three-page sample.
// Numeric pins refreshed from the regenerated PDF using pdf.ParsePageOps.
func TestOutputFixture37OrphansCSS(t *testing.T) {
	committed := readCommittedOps(t, "fixture-37-orphans-css.pdf")
	fresh := freshOps(t, "fixture-37-orphans-css.html")

	assertPageOpsMatch(t, committed, fresh)

	blue := [3]float64{26.0 / 255, 61.0 / 255, 109.0 / 255}
	body := [3]float64{28.0 / 255, 28.0 / 255, 28.0 / 255}

	assertOpsTextRun(t, committed, 1, "CSS orphans and widows", 28.346, 803.285, 12.8, "LiberationSans-Bold", blue)
	assertOpsTextRun(t, committed, 1, "OW-CSS-KEEP-BLOCK", 49.38, 165.913, 8.8, "LiberationSans-Bold", blue)
	assertOpsTextRun(
		t,
		committed,
		2,
		"Trailing page-two prose. Marker OW-CSS-TRAIL-03.",
		28.346,
		732.65,
		8,
		"LiberationSans-Regular",
		body,
	)

	assertFixtureOpsShape(t, committed, 2, 49, 0, 0, 0, [4]float64{0, 0, 595, 842})
}
