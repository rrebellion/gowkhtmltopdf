package fixturetests

import "testing"

// TestOutputFixture29FloatBesideTable checks the floated table heading, the
// post-clear row, and the table header fill.
// Numeric pins refreshed from the regenerated PDF using pdf.ParsePageOps.
func TestOutputFixture29FloatBesideTable(t *testing.T) {
	committed := readCommittedOps(t, "fixture-29-float-beside-table.pdf")
	fresh := freshOps(t, "fixture-29-float-beside-table.html")

	assertPageOpsMatch(t, committed, fresh)

	blue := [3]float64{26.0 / 255, 61.0 / 255, 109.0 / 255}
	dark := [3]float64{34.0 / 255, 34.0 / 255, 34.0 / 255}

	assertOpsTextRun(
		t,
		committed,
		1,
		"Float-beside-table quality sample",
		28.346,
		804.567,
		11.2,
		"LiberationSans-Bold",
		blue,
	)
	assertOpsTextRun(
		t,
		committed,
		1,
		"FLOAT-TABLE-INFOBOX",
		442.65,
		801.97,
		6.4,
		"LiberationSans-Bold",
		[3]float64{1,
			1,
			1},
	)
	assertOpsTextRun(
		t,
		committed,
		1,
		"Post-clear full-width row FLOAT-AFTER-CLEAR-ROW",
		220.964,
		658.929,
		7.2,
		"LiberationSans-Regular",
		dark,
	)
	assertOpsFillRect(t, committed, 1, 439.05, 798, 126.4, 11.5, blue)

	assertFixtureOpsShape(t, committed, 1, 27, 34, 3, 0, [4]float64{0, 0, 595, 842})
}
