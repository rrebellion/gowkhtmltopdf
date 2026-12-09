package fixturetests

import "testing"

// TestOutputFixture56ArchitectureDiagram checks the first-page pipeline,
// a middle-page dependency heading, and the page-21 security heading.
// Measurements came from scripts/inspect_pdf_ops.py.
func TestOutputFixture56ArchitectureDiagram(t *testing.T) {
	committed := readCommittedOps(t, "fixture-56-architecture-diagram.pdf")
	fresh := freshOps(t, "fixture-56-architecture-diagram.html")

	assertPageOpsMatch(t, committed, fresh)

	ink := [3]float64{20.0 / 255, 32.0 / 255, 43.0 / 255}
	assertOpsTextRun(t, committed, 1, "Conversion pipeline ", 34.016, 620.573, 10.4, "LiberationSerif-Bold", ink)
	assertOpsTextRun(t, committed, 12, "Dependency DAG ", 47.416, 788.175, 11.2, "LiberationSerif-Bold", ink)
	assertOpsTextRun(t, committed, 14, "Security architecture ", 47.416, 788.175, 11.2, "LiberationSerif-Bold", ink)

	assertFixtureOpsShape(t, committed, 14, 1862, 2234, 13190, 9, [4]float64{0, 0, 595.28, 841.89})
}
