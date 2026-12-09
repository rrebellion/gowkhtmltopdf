package layout

import (
	"strings"
	"testing"
)

//nolint:cyclop // One fixture compares the inline-block baseline with its peer line box.
func TestInlineBlockBaselineUsesLastLineBox(t *testing.T) {
	t.Parallel()

	res := layoutHTML(t, `<html><body><div>
	<span style="display:inline-block"><span>FIRST</span><br><span>LAST</span></span>
	<span>PEER</span>
	</div></body></html>`, sheet(t, `body{margin:0;font-size:10pt}`))

	baselines := make(map[string]float64)

	for _, operation := range res.Ops {
		if operation.Kind != OpText {
			continue
		}
		text := strings.TrimSpace(operation.Text)

		if text == "LAST" || text == "PEER" {
			baselines[text] = operation.Y
		}
	}

	if baselines["LAST"] == 0 || baselines["PEER"] == 0 {
		t.Fatalf("missing baseline probes: %+v", baselines)
	}

	if !near(baselines["LAST"], baselines["PEER"]) {
		t.Fatalf("inline-block last-line baseline %.2f, peer baseline %.2f, want equal", baselines["LAST"], baselines["PEER"])
	}

	for _, b := range res.boxes {
		if b.node != nil && b.node.Attribute("style") == "display:inline-block" {
			t.Logf("inline-block height=%.2f firstBaseline=%.2f lastBaseline=%.2f", b.height, b.firstBaseline, b.lastBaseline)
		}
	}
}
