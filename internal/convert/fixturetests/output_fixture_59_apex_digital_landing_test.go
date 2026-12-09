package fixturetests

import "testing"

// TestOutputFixture59ApexDigitalLanding checks the first-page hero, the
// pricing section, the final navigation item, and the hero image placement.
// Numeric pins refreshed from the regenerated PDF using pdf.ParsePageOps.
func TestOutputFixture59ApexDigitalLanding(t *testing.T) {
	committed := readCommittedOps(t, "fixture-59-apex-digital-landing.pdf")
	fresh := freshOps(t, "fixture-59-apex-digital-landing.html")

	assertPageOpsMatch(t, committed, fresh)

	ink := [3]float64{15.0 / 255, 23.0 / 255, 42.0 / 255}
	assertOpsTextRun(t, committed, 1, "Design and Build", 62.816, 685.983, 24, "LiberationSans-Bold", ink)
	assertOpsTextRun(t, committed, 4, "Transparent Pricing", 195.35, 75.679, 21.6, "LiberationSans-Bold", ink)
	assertOpsTextRun(
		t,
		committed,
		6,
		"Home",
		189.352,
		428.116,
		9.6,
		"LiberationSans-Regular",
		[3]float64{148.0 / 255,
			163.0 / 255,
			184.0 / 255},
	)
	assertOpsImageBox(t, committed, 1, 62.916, 55.364, 468.918, 703.377)

	assertFixtureOpsShape(t, committed, 6, 64, 49, 132, 9, [4]float64{0, 0, 595, 842})
}
