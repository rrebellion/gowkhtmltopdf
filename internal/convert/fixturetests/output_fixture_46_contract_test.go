package fixturetests

import "testing"

// TestOutputFixture46Contract checks the agreement heading, contract metadata,
// and the two signature labels.
// Numeric pins refreshed from the regenerated PDF using pdf.ParsePageOps.
func TestOutputFixture46Contract(t *testing.T) {
	committed := readCommittedOps(t, "fixture-46-contract.pdf")
	fresh := freshOps(t, "fixture-46-contract.html")

	assertPageOpsMatch(t, committed, fresh)

	blue := [3]float64{40.0 / 255, 59.0 / 255, 82.0 / 255}
	black := [3]float64{32.0 / 255, 32.0 / 255, 32.0 / 255}

	assertOpsTextRun(
		t,
		committed,
		1,
		"Professional Services Agreement",
		28.346,
		798.831,
		14.4,
		"LiberationSans-Bold",
		blue,
	)
	assertOpsTextRun(
		t,
		committed,
		1,
		"Northstar Labs GmbH",
		33.946,
		744.219,
		7.6,
		"LiberationSans-Regular",
		[3]float64{32.0 / 255,
			32.0 / 255,
			32.0 / 255},
	)
	assertOpsTextRun(
		t,
		committed,
		1,
		"For Meridian Systems AG",
		297.975,
		472.135,
		7.6,
		"LiberationSans-Regular",
		black,
	)

	assertFixtureOpsShape(t, committed, 1, 33, 11, 1, 0, [4]float64{0, 0, 595, 842})
}
