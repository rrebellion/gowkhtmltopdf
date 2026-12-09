package fixturetests

import "testing"

// TestOutputFixture32FlexGridFull checks the Stage A/B heading, flex labels,
// and the grid's final cell.
// Numeric pins refreshed from the regenerated PDF using pdf.ParsePageOps.
func TestOutputFixture32FlexGridFull(t *testing.T) {
	committed := readCommittedOps(t, "fixture-32-flex-grid-full.pdf")
	fresh := freshOps(t, "fixture-32-flex-grid-full.html")

	assertPageOpsMatch(t, committed, fresh)

	dark := [3]float64{34.0 / 255, 34.0 / 255, 34.0 / 255}
	assertOpsTextRun(t, committed, 1, "Flex & grid Stage A/B", 36.5, 804.523, 11.2, "LiberationSans-Bold", dark)
	assertOpsTextRun(
		t,
		committed,
		1,
		"Items A",
		36.5,
		777.17,
		6.4,
		"LiberationSans-Regular",
		[3]float64{85.0 / 255,
			85.0 / 255,
			85.0 / 255},
	)
	assertOpsTextRun(t, committed, 1, "Grow (flex: 1 1 auto)", 42.9, 675.729, 7.2, "LiberationSans-Regular", dark)
	assertOpsFillRect(t, committed, 1, 36.5, 732.7, 200, 41.6, [3]float64{227.0 / 255, 242.0 / 255, 253.0 / 255})

	assertFixtureOpsShape(t, committed, 1, 21, 48, 15, 0, [4]float64{0, 0, 595, 842})
}
