//nolint:dupl // fixture contracts intentionally keep their measured assertions local
package fixturetests

import "testing"

// TestOutputFixture64Next72Props checks the masthead, the fixture needle, two
// later property rows, and the first local image placement.
// Numeric pins refreshed from the regenerated PDF using pdf.ParsePageOps.
func TestOutputFixture64Next72Props(t *testing.T) {
	committed := readCommittedOps(t, "fixture-64-next-72-props.pdf")
	fresh := freshOps(t, "fixture-64-next-72-props.html")

	assertPageOpsMatch(t, committed, fresh)

	blue := [3]float64{31.0 / 255, 75.0 / 255, 153.0 / 255}
	assertOpsTextRun(
		t,
		committed,
		1,
		"font-feature-settings to counter-set",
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
		"NEXT-72-PROPS",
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
		"aspect-ratio",
		60.616,
		204.924,
		6.8,
		"LiberationMono-Regular",
		[3]float64{16.0 / 255,
			58.0 / 255,
			122.0 / 255},
	)
	assertOpsTextRun(
		t,
		committed,
		1,
		"counter-set",
		168.416,
		794.227,
		12.8,
		"LiberationSans-Bold",
		[3]float64{16.0 / 255,
			58.0 / 255,
			122.0 / 255},
	)
	assertOpsImageBox(t, committed, 1, 34.016, 782.674, 72, 21.6)

	assertFixtureOpsShape(t, committed, 5, 848, 2192, 284, 6, [4]float64{0, 0, 595.28, 841.89})
}
