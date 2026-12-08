package fixturetests

import "testing"

// TestOutputFixture40TransformBadge checks the transformed badge, its white
// label, and the sibling that remains in normal flow.
// Numeric pins refreshed from the regenerated PDF using pdf.ParsePageOps.
func TestOutputFixture40TransformBadge(t *testing.T) {
	committed := readCommittedOps(t, "fixture-40-transform-badge.pdf")
	fresh := freshOps(t, "fixture-40-transform-badge.html")

	assertPageOpsMatch(t, committed, fresh)

	black := [3]float64{0, 0, 0}
	assertOpsTextRun(t, committed, 1, "Static transform badge", 47.7, 803.241, 12.8, "LiberationSans-Bold", black)
	assertOpsTextRun(t, committed, 1, "NEW", 54.658, 779.838, 7.2, "LiberationSans-Bold", [3]float64{1, 1, 1})
	assertOpsTextRun(t, committed, 1, "Sibling stays in flow", 83.698, 781.647, 8.8, "LiberationSans-Regular", black)
	assertOpsFillRect(t, committed, 1, 46.699, 774.762, 31.443, 17.892, [3]float64{198.0 / 255, 40.0 / 255, 40.0 / 255})

	assertFixtureOpsShape(t, committed, 1, 5, 152, 5, 0, [4]float64{0, 0, 595, 842})
}
