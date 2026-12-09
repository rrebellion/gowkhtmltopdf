package fixturetests

import "testing"

// TestOutputFixture53AsteriaObservatoryPoster checks the poster title, archive
// year, and the local illustration placement.
// Numeric pins refreshed from the regenerated PDF using pdf.ParsePageOps.
func TestOutputFixture53AsteriaObservatoryPoster(t *testing.T) {
	committed := readCommittedOps(t, "fixture-53-asteria-observatory-poster.pdf")
	fresh := freshOps(t, "fixture-53-asteria-observatory-poster.html")

	assertPageOpsMatch(t, committed, fresh)

	assertOpsTextRun(
		t,
		committed,
		1,
		"Asteria Sky Archive",
		57.98,
		200.517,
		25.6,
		"LiberationSans-Bold",
		[3]float64{251.0 / 255,
			244.0 / 255,
			230.0 / 255},
	)
	assertOpsTextRun(
		t,
		committed,
		1,
		"2026",
		519.487,
		151.174,
		6.4,
		"LiberationMono-Regular",
		[3]float64{183.0 / 255,
			200.0 / 255,
			202.0 / 255},
	)
	assertOpsImageBox(t, committed, 1, 28.5, 262.096, 537.75, 551.404)

	assertFixtureOpsShape(t, committed, 1, 7, 1, 3, 1, [4]float64{0, 0, 595, 842})
}
