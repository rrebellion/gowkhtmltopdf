package fixturetests

import "testing"

// TestOutputFixture25FlexRow checks the flex row title and the right edge of
// the three-item row.
// Numeric pins refreshed from the regenerated PDF using pdf.ParsePageOps.
func TestOutputFixture25FlexRow(t *testing.T) {
	committed := readCommittedOps(t, "fixture-25-flex-row.pdf")
	fresh := freshOps(t, "fixture-25-flex-row.html")

	assertPageOpsMatch(t, committed, fresh)

	black := [3]float64{0, 0, 0}
	assertOpsTextRun(t, committed, 1, "Flex row lite", 38.1, 800.676, 16, "LiberationSans-Bold", black)
	assertOpsTextRun(t, committed, 1, "Growing middle column", 123.7, 771.568, 8, "LiberationSans-Regular", black)
	assertOpsTextRun(t, committed, 1, "Right", 483.85, 771.568, 8, "LiberationSans-Regular", black)

	assertFixtureOpsShape(t, committed, 1, 4, 4, 3, 0, [4]float64{0, 0, 595, 842})
}
