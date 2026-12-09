package fixturetests

import "testing"

// TestOutputFixture60ImplementedPropsA checks the masthead, the fixture
// needle, the final page gallery label, and the first local image placement.
// Numeric pins refreshed from the regenerated PDF using pdf.ParsePageOps.
func TestOutputFixture60ImplementedPropsA(t *testing.T) {
	committed := readCommittedOps(t, "fixture-60-implemented-props-a.pdf")
	fresh := freshOps(t, "fixture-60-implemented-props-a.html")

	assertPageOpsMatch(t, committed, fresh)

	blue := [3]float64{31.0 / 255, 75.0 / 255, 153.0 / 255}
	assertOpsTextRun(
		t,
		committed,
		1,
		"Implemented CSS audit A",
		168.416,
		794.227,
		12.8,
		"LiberationSans-Bold",
		blue,
	)
	assertOpsTextRun(
		t,
		committed,
		1,
		"IMPLEMENTED-PROPS-A",
		38.816,
		758.109,
		7.6,
		"LiberationSans-Regular",
		[3]float64{1,
			1,
			1},
	)
	assertOpsTextRun(
		t,
		committed,
		6,
		"network images",
		34.016,
		682.396,
		6.4,
		"LiberationSans-Regular",
		[3]float64{85.0 / 255,
			85.0 / 255,
			102.0 / 255},
	)
	assertOpsImageBox(t, committed, 1, 34.016, 782.674, 72, 21.6)

	assertFixtureOpsShape(t, committed, 6, 776, 1828, 473, 118, [4]float64{0, 0, 595.28, 841.89})
}
