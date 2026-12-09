package fixturetests

import "testing"

// TestOutputFixture54EmberHarborStorybook checks the first-page story title,
// the final-page illustration note, and all three illustration placements.
// Numeric pins refreshed from the regenerated PDF using pdf.ParsePageOps.
func TestOutputFixture54EmberHarborStorybook(t *testing.T) {
	committed := readCommittedOps(t, "fixture-54-ember-harbor-storybook.pdf")
	fresh := freshOps(t, "fixture-54-ember-harbor-storybook.html")

	assertPageOpsMatch(t, committed, fresh)

	assertOpsTextRun(
		t,
		committed,
		1,
		"Ember Harbor",
		60.248,
		210.312,
		22.4,
		"LiberationSerif-Bold",
		[3]float64{243.0 / 255,
			198.0 / 255,
			107.0 / 255},
	)
	assertOpsTextRun(
		t,
		committed,
		4,
		"Illustrations are local assets shared with the Asteria fixtures.",
		60.094,
		623.403,
		6.8,
		"LiberationSans-Regular",
		[3]float64{96.0 / 255,
			112.0 / 255,
			120.0 / 255},
	)
	assertOpsImageBox(t, committed, 1, 28.5, 262.096, 537.75, 551.404)
	assertOpsImageBox(t, committed, 2, 60.094, 517.681, 362.835, 248.031)
	assertOpsImageBox(t, committed, 3, 60.094, 517.681, 362.835, 248.031)

	assertFixtureOpsShape(t, committed, 4, 27, 1, 7, 3, [4]float64{0, 0, 595, 842})
}
