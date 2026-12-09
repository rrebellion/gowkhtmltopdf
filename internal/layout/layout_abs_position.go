package layout

import "github.com/rrebellion/gowkhtmltopdf/internal/html"

// buildOutOfFlow places absolute (viewportFixed=false) or fixed
// (viewportFixed=true) boxes. Fixed under a transformed ancestor is absolute
// (caller passes viewportFixed=false). Fixed ops are marked by build().
//
//nolint:cyclop,funlen // Placement coordinates sizing and containing-block rules in one pass.
func (e *engine) buildOutOfFlow(node *html.Node, sty ResolvedStyle, availW, x, y float64, viewportFixed bool) *box {
	cbX, cbY, cbW := x, y, availW
	if viewportFixed {
		cbX, cbY = 0, 0

		cbW = e.opts.Width
		if cbW <= 0 {
			cbW = availW
		}
	}

	start := len(e.ops)

	buildW := e.absoluteBuildWidth(node, sty, cbW)

	cbHeight := -1.0
	if data, ok := e.absCBData[node]; ok {
		cbHeight = data.height
	}
	previousCB := e.flowCBHeight

	if cbHeight >= 0 {
		e.flowCBHeight = &cbHeight
	}

	defer func() { e.flowCBHeight = previousCB }()

	var boxNode *box

	switch node.Name {
	case cssTagImg:
		boxNode = e.buildImage(node, sty, cbX, cbY, true)
	case cssTagSVG:
		boxNode = e.buildSVGInWidth(node, sty, buildW, cbX, cbY)
	case "hr":
		boxNode = e.buildHR(node, sty, buildW, cbX, cbY)
	default:
		boxNode = e.buildInFlowDisplay(node, sty, buildW, cbX, cbY)
	}

	if boxNode == nil {
		return nil
	}

	boxNode.opStart, boxNode.opEnd = start, len(e.ops)-1

	absX := cbX

	switch {
	case sty.LeftAuto && sty.RightAuto:
		if data, ok := e.absCBData[node]; ok {
			absX = data.staticX + e.scalePt(sty.MarginLeft)
		}
	case !sty.LeftAuto:
		absX = cbX + e.scalePt(sty.Left)
	case !sty.RightAuto:
		absX = cbX + cbW - boxNode.w - e.scalePt(sty.Right)
	}

	cbH := cbHeight
	absY := e.resolveAbsY(sty, boxNode, cbY, viewportFixed, cbH)

	if sty.TopAuto && sty.BottomAuto {
		if data, ok := e.absCBData[node]; ok {
			absY = data.staticY + e.scalePt(sty.MarginTop)
		}
	}

	dx, dy := absX-boxNode.x, absY-boxNode.y
	boxNode.x, boxNode.y = absX, absY
	e.shiftBoxOps(boxNode, dx, dy)

	return boxNode
}

func (e *engine) fixedViewportHeight(node *html.Node) float64 {
	for current := node; current != nil; current = current.Parent {
		if current.Name != htmlRootName && current.Name != htmlBodyTag {
			continue
		}

		style := e.stylePtr(current)
		if style != nil && style.Height >= 0 {
			return e.scalePt(style.Height + style.verticalChrome(e))
		}
	}

	return 0
}

// absoluteBuildWidth is the width available while building an abspos/fixed box.
// Specified width uses the containing block as the build ceiling. When left and
// right are both set, width fills the remaining space. Otherwise width is
// shrink-to-fit capped by the remaining CB space (CSS 2.1 §10.3.7).
func (e *engine) absoluteBuildWidth(node *html.Node, sty ResolvedStyle, cbW float64) float64 {
	if sty.Width >= 0 || sty.WidthPercent >= 0 {
		return cbW
	}

	if !sty.LeftAuto && !sty.RightAuto {
		buildW := cbW - e.scalePt(sty.Left+sty.Right)
		if buildW < 0 {
			return 0
		}

		return buildW
	}

	avail := cbW
	if !sty.LeftAuto {
		avail -= e.scalePt(sty.Left)
	}

	if !sty.RightAuto {
		avail -= e.scalePt(sty.Right)
	}

	if avail < 0 {
		avail = 0
	}

	return e.floatIntrinsicAvail(node, sty, avail)
}

// resolveAbsY places the out-of-flow box vertically: top wins, then bottom
// (fixed resolves against the viewport bottom; absolute uses the containing
// block's bottom when its deferred height is known).
//
//nolint:cyclop // Vertical positioning resolves the ordered absolute inset cases.
func (e *engine) resolveAbsY(sty ResolvedStyle, boxNode *box, cbY float64, viewportFixed bool, cbH float64) float64 {
	if viewportFixed {
		cbH = e.opts.Height
		if pageH := e.fixedViewportHeight(boxNode.node); pageH > 0 {
			cbH = pageH
		}
	}

	if !sty.TopAuto {
		top := e.scalePt(sty.Top)
		if sty.TopPercentSet || (!sty.TopPercentSet && sty.TopPercent > 0) {
			top = cbH * sty.TopPercent / oneHundred
		}

		return cbY + top
	}

	if sty.BottomAuto {
		return cbY
	}

	bottom := e.scalePt(sty.Bottom)
	if sty.BottomPercentSet || (!sty.BottomPercentSet && sty.BottomPercent > 0) {
		bottom = cbH * sty.BottomPercent / oneHundred
	}

	if viewportFixed {
		return cbH - boxNode.height - bottom
	}

	if cbH >= 0 {
		return cbY + cbH - boxNode.height - bottom
	}

	return cbY + bottom
}
