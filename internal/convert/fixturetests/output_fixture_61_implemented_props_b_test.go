//nolint:dupl // fixture contracts intentionally keep their measured assertions local
package fixturetests

import "testing"

// TestOutputFixture61ImplementedPropsB checks the masthead, the fixture
// needle, a code-property row, the final page gallery label, and one image.
// Numeric pins refreshed from the regenerated PDF using pdf.ParsePageOps.
func TestOutputFixture61ImplementedPropsB(t *testing.T) {
	committed := readCommittedOps(t, "fixture-61-implemented-props-b.pdf")
	fresh := freshOps(t, "fixture-61-implemented-props-b.html")

	assertPageOpsMatch(t, committed, fresh)

	blue := [3]float64{31.0 / 255, 75.0 / 255, 153.0 / 255}
	assertOpsTextRun(
		t,
		committed,
		1,
		"Implemented CSS audit B",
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
		"IMPLEMENTED-PROPS-B",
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
		5,
		"image-orientation",
		60.616,
		584.795,
		6.8,
		"LiberationMono-Regular",
		[3]float64{16.0 / 255,
			58.0 / 255,
			122.0 / 255},
	)
	assertOpsTextRun(
		t,
		committed,
		6,
		"network images",
		34.016,
		150.316,
		6.4,
		"LiberationSans-Regular",
		[3]float64{85.0 / 255,
			85.0 / 255,
			102.0 / 255},
	)
	assertOpsImageBox(t, committed, 1, 34.016, 782.674, 72, 21.6)

	assertFixtureOpsShape(t, committed, 6, 900, 4789, 447, 8, [4]float64{0, 0, 595.28, 841.89})
}
