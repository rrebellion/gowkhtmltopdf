package fixturetests

import "testing"

// TestOutputFixture49NightTrainPoster checks the poster title, edition year,
// and the full-width local illustration.
// Numeric pins refreshed from the regenerated PDF using pdf.ParsePageOps.
func TestOutputFixture49NightTrainPoster(t *testing.T) {
	committed := readCommittedOps(t, "fixture-49-night-train-poster.pdf")
	fresh := freshOps(t, "fixture-49-night-train-poster.html")

	assertPageOpsMatch(t, committed, fresh)

	assertOpsTextRun(
		t,
		committed,
		1,
		"The Night Line",
		57.98,
		200.676,
		25.6,
		"LiberationSerif-Bold",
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
