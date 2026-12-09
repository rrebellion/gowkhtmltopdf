package fixturetests

import "testing"

// TestOutputFixture43ComplexDossier checks the first-page readiness text, the
// fifth-page release decision, and a dossier image placement.
// Numeric pins refreshed from the regenerated PDF using pdf.ParsePageOps.
func TestOutputFixture43ComplexDossier(t *testing.T) {
	committed := readCommittedOps(t, "fixture-43-complex-dossier.pdf")
	fresh := freshOps(t, "fixture-43-complex-dossier.html")

	assertPageOpsMatch(t, committed, fresh)

	assertOpsTextRun(
		t,
		committed,
		1,
		"Launch candidate",
		50.503,
		663.475,
		6,
		"LiberationSans-Bold",
		[3]float64{33.0 / 255,
			100.0 / 255,
			63.0 / 255},
	)
	assertOpsTextRun(
		t,
		committed,
		5,
		"Controlled rollout authorization",
		35.15,
		750.571,
		11.2,
		"LiberationSans-Bold",
		[3]float64{18.0 / 255,
			59.0 / 255,
			93.0 / 255},
	)
	assertOpsImageBox(t, committed, 1, 442.647, 685.509, 105.6, 69.646)

	assertFixtureOpsShape(t, committed, 5, 342, 361, 117, 6, [4]float64{0, 0, 595, 842})
}
