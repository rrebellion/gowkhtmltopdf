package fixturetests

import "testing"

// TestOutputFixture28FlexWrapGridFixed checks the first-page heading and the
// second-page body while the fixed header remains present on both pages.
// Numeric pins refreshed from the regenerated PDF using pdf.ParsePageOps.
func TestOutputFixture28FlexWrapGridFixed(t *testing.T) {
	committed := readCommittedOps(t, "fixture-28-flex-wrap-grid-fixed.pdf")
	fresh := freshOps(t, "fixture-28-flex-wrap-grid-fixed.html")

	assertPageOpsMatch(t, committed, fresh)

	black := [3]float64{0, 0, 0}
	assertOpsTextRun(t, committed, 1, "Wrap + grid", 38.1, 800.676, 16, "LiberationSans-Bold", black)
	assertOpsTextRun(t, committed, 2, "Page two body ", 37.946, 799.132, 8, "LiberationSans-Regular", black)
	assertOpsTextRun(t, committed, 2, "FIXED", 501.45, 802.77, 6.4, "LiberationSans-Regular", [3]float64{1, 1, 1})

	assertFixtureOpsShape(t, committed, 2, 14, 8, 10, 0, [4]float64{0, 0, 595, 842})
}
