package fixturetests

import "testing"

// TestOutputFixture33FlexCyclicBasis checks the definite-basis heading and
// the content-sized sibling in the indefinite column case.
// Numeric pins refreshed from the regenerated PDF using pdf.ParsePageOps.
func TestOutputFixture33FlexCyclicBasis(t *testing.T) {
	committed := readCommittedOps(t, "fixture-33-flex-cyclic-basis.pdf")
	fresh := freshOps(t, "fixture-33-flex-cyclic-basis.html")

	assertPageOpsMatch(t, committed, fresh)

	dark := [3]float64{34.0 / 255, 34.0 / 255, 34.0 / 255}
	assertOpsTextRun(t, committed, 1, "Flex cyclic percentage basis", 36.5, 804.523, 11.2, "LiberationSans-Bold", dark)
	assertOpsTextRun(
		t,
		committed,
		1,
		"Definite row ",
		36.5,
		787.247,
		8.8,
		"LiberationSans-Bold",
		[3]float64{51.0 / 255,
			51.0 / 255,
			51.0 / 255},
	)
	assertOpsTextRun(t, committed, 1, "Auto basis sibling", 45.3, 571.729, 7.2, "LiberationSans-Regular", dark)

	assertFixtureOpsShape(t, committed, 1, 23, 13, 9, 0, [4]float64{0, 0, 595, 842})
}
