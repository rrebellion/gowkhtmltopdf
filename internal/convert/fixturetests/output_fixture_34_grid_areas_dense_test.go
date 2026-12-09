package fixturetests

import "testing"

// TestOutputFixture34GridAreasDense checks named-area placement and dense
// auto-flow headings in the one-page sample.
// Numeric pins refreshed from the regenerated PDF using pdf.ParsePageOps.
func TestOutputFixture34GridAreasDense(t *testing.T) {
	committed := readCommittedOps(t, "fixture-34-grid-areas-dense.pdf")
	fresh := freshOps(t, "fixture-34-grid-areas-dense.html")

	assertPageOpsMatch(t, committed, fresh)

	dark := [3]float64{34.0 / 255, 34.0 / 255, 34.0 / 255}
	label := [3]float64{51.0 / 255, 51.0 / 255, 51.0 / 255}

	assertOpsTextRun(t, committed, 1, "Grid areas + dense auto-flow", 36.5, 804.523, 11.2, "LiberationSans-Bold", dark)
	assertOpsTextRun(t, committed, 1, "Named template areas", 36.5, 787.247, 8.8, "LiberationSans-Bold", label)
	assertOpsTextRun(t, committed, 1, "Dense auto-flow", 36.5, 628.047, 8.8, "LiberationSans-Bold", label)
	assertOpsFillRect(t, committed, 1, 36.5, 694.3, 224, 80, [3]float64{227.0 / 255, 242.0 / 255, 253.0 / 255})

	assertFixtureOpsShape(t, committed, 1, 21, 52, 13, 0, [4]float64{0, 0, 595, 842})
}
