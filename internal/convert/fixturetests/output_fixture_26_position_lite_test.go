package fixturetests

import "testing"

// TestOutputFixture26PositionLite checks the relative block and absolute
// overlay positions in the one-page sample.
// Numeric pins refreshed from the regenerated PDF using pdf.ParsePageOps.
func TestOutputFixture26PositionLite(t *testing.T) {
	committed := readCommittedOps(t, "fixture-26-position-lite.pdf")
	fresh := freshOps(t, "fixture-26-position-lite.html")

	assertPageOpsMatch(t, committed, fresh)

	black := [3]float64{0, 0, 0}
	assertOpsTextRun(t, committed, 1, "Position lite", 41.3, 800.676, 16, "LiberationSans-Bold", black)
	assertOpsTextRun(t, committed, 1, "Relatively offset block", 58.1, 768.368, 8, "LiberationSans-Regular", black)
	assertOpsTextRun(t, committed, 1, "Absolute overlay", 65.3, 733.968, 8, "LiberationSans-Regular", black)

	assertFixtureOpsShape(t, committed, 1, 4, 392, 2, 0, [4]float64{0, 0, 595, 842})
}
