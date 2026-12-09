package fixturetests

import "testing"

// TestOutputFixture57VanguardTelemetryAudit checks the masthead, the full
// implemented-property needle, and the final probe gallery heading.
// Numeric pins refreshed from the regenerated PDF using pdf.ParsePageOps.
func TestOutputFixture57VanguardTelemetryAudit(t *testing.T) {
	committed := readCommittedOps(t, "fixture-57-vanguard-telemetry-audit.pdf")
	fresh := freshOps(t, "fixture-57-vanguard-telemetry-audit.html")

	assertPageOpsMatch(t, committed, fresh)

	assertOpsTextRun(
		t,
		committed,
		1,
		"VANGUARD-IV ARCHITECTURE",
		194,
		798.238,
		6.693,
		"LiberationSans",
		[3]float64{9.0 / 255,
			168.0 / 255,
			225.0 / 255},
	)
	assertOpsTextRun(
		t,
		committed,
		3,
		"NEEDLE-MARK: VANGUARD-CSS-356-IMPLEMENTED",
		34.016,
		776.145,
		6.3,
		"LiberationSans-Regular",
		[3]float64{84.0 / 255,
			99.0 / 255,
			120.0 / 255},
	)
	assertOpsTextRun(
		t,
		committed,
		9,
		"Implemented CSS probe gallery 6/6 (356 properties)",
		34.016,
		797.606,
		9.449,
		"LiberationSans",
		[3]float64{25.0 / 255,
			44.0 / 255,
			87.0 / 255},
	)

	assertFixtureOpsShape(t, committed, 9, 919, 3195, 949, 237, [4]float64{0, 0, 595.28, 841.89})
}
