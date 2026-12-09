package fixturetests

import "testing"

// TestOutputFixture42ContainerInlineSize checks the wide container query
// branch and its green matched result.
// Numeric pins refreshed from the regenerated PDF using pdf.ParsePageOps.
func TestOutputFixture42ContainerInlineSize(t *testing.T) {
	committed := readCommittedOps(t, "fixture-42-container-inline-size.pdf")
	fresh := freshOps(t, "fixture-42-container-inline-size.html")

	assertPageOpsMatch(t, committed, fresh)

	assertOpsTextRun(
		t,
		committed,
		1,
		"Wide card (matches @container",
		54.9,
		780.359,
		14.4,
		"LiberationSans-Bold",
		[3]float64{204.0 / 255,
			0,
			0},
	)
	assertOpsTextRun(
		t,
		committed,
		1,
		"matched.",
		54.1,
		613.806,
		9.6,
		"LiberationSans-Bold",
		[3]float64{0,
			102.0 / 255,
			0},
	)
	assertOpsStrokeSegment(
		t,
		committed,
		1,
		47.7,
		813.5,
		287.7,
		813.5,
		[3]float64{34.0 / 255,
			68.0 / 255,
			102.0 / 255},
		0.8,
	)

	assertFixtureOpsShape(t, committed, 1, 8, 8, 1, 0, [4]float64{0, 0, 595, 842})
}
