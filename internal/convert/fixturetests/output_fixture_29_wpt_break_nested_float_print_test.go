package fixturetests

import "testing"

// TestOutputFixture29WPTBreakNestedFloatPrint checks the semantic label and
// the green float fragment on the three custom-sized pages.
// Numeric pins refreshed from the regenerated PDF using pdf.ParsePageOps.
func TestOutputFixture29WPTBreakNestedFloatPrint(t *testing.T) {
	committed := readCommittedOps(t, "fixture-29-wpt-break-nested-float-print.pdf")
	fresh := freshOps(t, "fixture-29-wpt-break-nested-float-print.html")

	assertPageOpsMatch(t, committed, fresh)

	assertOpsTextRun(
		t,
		committed,
		1,
		"Case 29 nested float fragmentation",
		37.6,
		173.318,
		6.6,
		"LiberationSans",
		[3]float64{0,
			0,
			0},
	)
	assertOpsFillRect(t, committed, 1, 36, 36, 115.2, 144, [3]float64{22.0 / 255, 163.0 / 255, 74.0 / 255})

	assertFixtureOpsShape(t, committed, 3, 1, 0, 3, 0, [4]float64{0, 0, 360, 216})
}
