package layout

import (
	"math"

	"github.com/rrebellion/gowkhtmltopdf/internal/html"
)

// initialPrintMargin clips positive flow margins at the first page edge.
// WebKit's RenderBlock::collapseMargins clamps to nextPageLogicalTop, which
// is the current position when flow is exactly at a page edge. Padding and
// borders have already advanced y and must not be discarded with the margin.
// Later page edges are handled by the paint-time pagination passes.
//
//nolint:cyclop // Print start margin resolves root, first-child, and padding interactions in order.
func (e *engine) initialPrintMargin(node *html.Node, style ResolvedStyle, y, margin float64) float64 {
	if e.opts.Media != "print" || e.opts.Height <= 0 || e.noEmit ||
		style.MarginBreak == marginBreakKeep || margin <= 0 || math.Abs(y) > layoutEpsilon {
		return margin
	}

	// Cell measurement uses a local origin, not the page origin. Independently
	// positioned boxes and atomic formatting contexts have local flow too.
	for parent := node.Parent; parent != nil; parent = parent.Parent {
		parentStyle := e.stylePtr(parent)
		switch parentStyle.Display {
		case displayTableCell, displayFlex, displayInlineFlex, displayGrid, displayInlineGrid, "inline-block":
			return margin
		}

		if parentStyle.Position == positionAbsolute || parentStyle.Position == positionFixed ||
			(parentStyle.Float != "" && parentStyle.Float != cssDisplayNone) {
			return margin
		}
	}

	return 0
}
