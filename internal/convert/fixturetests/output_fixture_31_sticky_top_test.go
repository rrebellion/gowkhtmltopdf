package fixturetests

import "testing"

// TestOutputFixture31StickyTop checks the sticky bar in its authored fragment
// and the non-repeated trailing content on page two.
// Numeric pins refreshed from the regenerated PDF using pdf.ParsePageOps.
func TestOutputFixture31StickyTop(t *testing.T) {
	committed := readCommittedOps(t, "fixture-31-sticky-top.pdf")
	fresh := freshOps(t, "fixture-31-sticky-top.html")

	assertPageOpsMatch(t, committed, fresh)

	black := [3]float64{0, 0, 0}
	assertOpsTextRun(
		t,
		committed,
		1,
		"Sticky print scrollport",
		41.3,
		803.241,
		12.8,
		"LiberationSans-Bold",
		black,
	)
	assertOpsTextRun(
		t,
		committed,
		1,
		"Section header (sticky top:0)",
		50.1,
		776.847,
		8.8,
		"LiberationSans-Bold",
		[3]float64{1,
			1,
			1},
	)
	assertOpsTextRun(
		t,
		committed,
		1,
		"After the section: sticky must not replicate here like position:fixed.",
		48.5,
		54.447,
		8.8,
		"LiberationSans-Regular",
		black,
	)

	assertFixtureOpsShape(t, committed, 1, 108, 398, 38, 0, [4]float64{0, 0, 595, 842})
}
