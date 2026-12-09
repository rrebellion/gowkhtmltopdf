package fixturetests

import "testing"

// TestOutputFixture36HFNestedFlex checks the body, nested header, nested
// footer, and header logo. requestForFixture attaches both companions.
// Numeric pins refreshed from the regenerated PDF using pdf.ParsePageOps.
func TestOutputFixture36HFNestedFlex(t *testing.T) {
	committed := readCommittedOps(t, "fixture-36-hf-nested-flex.pdf")
	fresh := freshOps(t, "fixture-36-hf-nested-flex.html")

	assertPageOpsMatch(t, committed, fresh)

	blue := [3]float64{26.0 / 255, 61.0 / 255, 109.0 / 255}
	body := [3]float64{34.0 / 255, 34.0 / 255, 34.0 / 255}

	assertOpsTextRun(t, committed, 1, "Nested HTML header/footer", 28.5, 786.741, 12.8, "LiberationSans-Bold", blue)
	assertOpsTextRun(t, committed, 1, "Nested HF flex header", 36.5, 825.787, 9, "LiberationSans-Regular", blue)
	assertOpsTextRun(t, committed, 1, "Target section", 28.5, 729.129, 10.4, "LiberationSans-Bold", body)
	assertOpsTextRun(
		t,
		committed,
		1,
		"Nested HF footer ",
		240.678,
		9.588,
		8,
		"LiberationSans-Regular",
		[3]float64{85.0 / 255,
			85.0 / 255,
			85.0 / 255},
	)
	assertOpsImageBox(t, committed, 1, 36.5, 833, 30, 9)

	assertFixtureOpsShape(t, committed, 1, 15, 2, 0, 1, [4]float64{0, 0, 595, 842})
}
