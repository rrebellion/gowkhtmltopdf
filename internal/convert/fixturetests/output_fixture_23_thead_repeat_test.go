package fixturetests

import "testing"

// TestOutputFixture23TheadRepeat checks that the table heading is painted on
// both the first and continuation pages.
// Numeric pins refreshed from the regenerated PDF using pdf.ParsePageOps.
func TestOutputFixture23TheadRepeat(t *testing.T) {
	committed := readCommittedOps(t, "fixture-23-thead-repeat.pdf")
	fresh := freshOps(t, "fixture-23-thead-repeat.html")

	assertPageOpsMatch(t, committed, fresh)

	blue := [3]float64{26.0 / 255, 61.0 / 255, 109.0 / 255}
	assertOpsTextRun(t, committed, 1, "Statement ST-23-1001", 28.346, 804.567, 11.2, "LiberationSans-Bold", blue)
	assertOpsTextRun(t, committed, 1, "Line", 32.746, 787.973, 7.2, "LiberationSans-Bold", [3]float64{1, 1, 1})
	assertOpsTextRun(t, committed, 2, "Line", 32.746, 803.973, 7.2, "LiberationSans-Bold", [3]float64{1, 1, 1})
	assertOpsFillRect(t, committed, 1, 28.5, 783.7, 43.02, 13.8, blue)

	assertFixtureOpsShape(t, committed, 2, 249, 563, 8, 0, [4]float64{0, 0, 595, 842})
}
