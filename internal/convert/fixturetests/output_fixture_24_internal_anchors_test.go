package fixturetests

import "testing"

// TestOutputFixture24InternalAnchors checks both the source heading and the
// destination heading reached by the internal fragment links.
// Numeric pins refreshed from the regenerated PDF using pdf.ParsePageOps.
func TestOutputFixture24InternalAnchors(t *testing.T) {
	committed := readCommittedOps(t, "fixture-24-internal-anchors.pdf")
	fresh := freshOps(t, "fixture-24-internal-anchors.html")

	assertPageOpsMatch(t, committed, fresh)

	dark := [3]float64{34.0 / 255, 34.0 / 255, 34.0 / 255}
	assertOpsTextRun(t, committed, 1, "Internal link report", 33.3, 801.959, 14.4, "LiberationSans-Bold", dark)
	assertOpsTextRun(t, committed, 2, "Appendix", 33.3, 800.764, 13.2, "LiberationSans-Bold", dark)
	assertOpsTextRun(
		t,
		committed,
		2,
		"Secondary destination used by the second fragment link.",
		33.3,
		736.223,
		8.8,
		"LiberationSans-Regular",
		dark,
	)

	assertFixtureOpsShape(t, committed, 2, 10, 2, 0, 0, [4]float64{0, 0, 595, 842})
}
