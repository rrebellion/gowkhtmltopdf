package fixturetests

import "testing"

// TestOutputFixture41HasSelector checks the article border and the warning
// row selected by the relational selector.
// Numeric pins refreshed from the regenerated PDF using pdf.ParsePageOps.
func TestOutputFixture41HasSelector(t *testing.T) {
	committed := readCommittedOps(t, "fixture-41-has-selector.pdf")
	fresh := freshOps(t, "fixture-41-has-selector.html")

	assertPageOpsMatch(t, committed, fresh)

	black := [3]float64{0, 0, 0}
	assertOpsTextRun(
		t,
		committed,
		1,
		"Article with a footnote should show a left border.",
		57.3,
		805.806,
		9.6,
		"LiberationSans-Regular",
		black,
	)
	assertOpsTextRun(
		t,
		committed,
		1,
		"warning cell highlights row",
		256.549,
		619.102,
		9.6,
		"LiberationSans-Regular",
		black,
	)
	assertOpsStrokeSegment(
		t,
		committed,
		1,
		49.3,
		811.9,
		49.3,
		786.3,
		[3]float64{34.0 / 255,
			68.0 / 255,
			102.0 / 255},
		3.2,
	)

	assertFixtureOpsShape(t, committed, 1, 13, 23, 4, 0, [4]float64{0, 0, 595, 842})
}
