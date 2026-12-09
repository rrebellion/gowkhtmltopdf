//nolint:dupl // fixture contracts intentionally keep their measured assertions local
package fixturetests

import "testing"

// TestOutputFixture62ImplementedPropsC checks the masthead, the fixture
// needle, two later property effects, and the first local image placement.
// Numeric pins refreshed from the regenerated PDF using pdf.ParsePageOps.
func TestOutputFixture62ImplementedPropsC(t *testing.T) {
	committed := readCommittedOps(t, "fixture-62-implemented-props-c.pdf")
	fresh := freshOps(t, "fixture-62-implemented-props-c.html")

	assertPageOpsMatch(t, committed, fresh)

	blue := [3]float64{31.0 / 255, 75.0 / 255, 153.0 / 255}
	assertOpsTextRun(
		t,
		committed,
		1,
		"Implemented CSS audit C",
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
		"IMPLEMENTED-PROPS-C",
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
		1,
		"object-view-box",
		60.616,
		215.067,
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
		"front (orange over blue).",
		229.165,
		522.367,
		6.8,
		"LiberationSans-Regular",
		[3]float64{26.0 / 255,
			31.0 / 255,
			36.0 / 255},
	)
	assertOpsImageBox(t, committed, 1, 34.016, 782.674, 72, 21.6)

	assertFixtureOpsShape(t, committed, 6, 822, 4884, 460, 7, [4]float64{0, 0, 595.28, 841.89})
}
