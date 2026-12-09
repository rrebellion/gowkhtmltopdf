package layout

import (
	"slices"

	"github.com/rrebellion/gowkhtmltopdf/internal/html"
)

// flexItemBaseHeight resolves the flex base size on the column main axis.
// mainSize is the flex container content-box height from resolveContentHeight.
// (−1 when height is auto / indefinite). Percentage flex-basis against an
// indefinite main size is treated as auto (content-based) — CSS Flexbox L1
// §9.2 cyclic %-sizing subset; do not resolve % as 0 silently.
//
//nolint:wsl // no-emit measurement must restore the engine flag before branching
func (e *engine) flexItemBaseHeight(node *html.Node, style ResolvedStyle, contentW, mainSize float64) float64 {
	padV := e.scalePt(style.PaddingTop) + e.scalePt(style.PaddingBottom) +
		e.scalePt(style.BorderTop.Width) + e.scalePt(style.BorderBottom.Width)

	if h, ok := e.flexSpecifiedBaseHeight(style, mainSize, padV); ok {
		return h
	}

	was := e.noEmit
	e.noEmit = true
	measured := e.build(node, contentW, 0, 0)
	e.noEmit = was
	height := 0.0
	if measured != nil {
		height = measured.height
	}

	if height <= 0 {
		height = padV
	}

	return height
}

func (e *engine) flexSpecifiedBaseHeight(style ResolvedStyle, mainSize, padV float64) (float64, bool) {
	switch {
	case style.FlexBasisPercent >= 0 && mainSize >= 0:
		return e.flexBoxSized(style, mainSize*style.FlexBasisPercent/oneHundred, padV), true
	case style.FlexBasis >= 0:
		return e.flexBoxSized(style, e.scalePt(style.FlexBasis), padV), true
	case style.HeightPercent >= 0 && mainSize >= 0:
		return e.flexBoxSized(style, mainSize*style.HeightPercent/oneHundred, padV), true
	case style.Height >= 0:
		return e.flexBoxSized(style, e.scalePt(style.Height), padV), true
	}

	return 0, false
}

// flexMinCrossMainSize is the column-axis content-based min-height floor
// (Flexbox §4.5 lite). mainSize is the definite flex container content height.
func (e *engine) flexMinCrossMainSize(node *html.Node, baseH, mainSize float64) float64 {
	cstate := e.stylePtr(node)
	floor := 0.0

	if cstate.MinHeightPercent >= 0 && mainSize >= 0 {
		floor = mainSize * cstate.MinHeightPercent / oneHundred
	} else if cstate.MinHeight > 0 {
		floor = e.scalePt(cstate.MinHeight)
	}

	if flexAutoMinSizeIsZero(cstate.Overflow) {
		return floor
	}

	padV := e.scalePt(cstate.PaddingTop) + e.scalePt(cstate.PaddingBottom) +
		e.scalePt(cstate.BorderTop.Width) + e.scalePt(cstate.BorderBottom.Width)
	// layoutCell flows the item's children while the container height is the
	// active percentage basis. Measure without emitting, or prependChrome
	// defers the child's background/border into e.deferredChrome and the ops
	// truncation below cannot drop it: finalizeChrome splices the stale entry
	// back at its old index (case-05 painted its percentage child a second
	// time at the container origin). Same contract as measureCellHeight.
	was := e.noEmit
	e.noEmit = true
	start := len(e.ops)
	contentSug := e.layoutCell(node, *cstate, indefiniteContentCap)
	e.ops = e.ops[:start]
	e.noEmit = was

	if contentSug < padV {
		contentSug = padV + e.scalePt(cstate.FontSize)*textLineHeightFactor
	}

	specSug := e.flexSpecifiedHeightSuggestion(*cstate, baseH, mainSize, padV)

	autoMin := contentSug
	if specSug >= 0 && specSug < autoMin {
		autoMin = specSug
	}

	if autoMin > floor {
		floor = autoMin
	}

	return floor
}

// flexAutoMinSizeIsZero separates flex sizing from sticky scrollport
// detection. overflow: clip clips paint but does not create a scroll
// container, so it keeps the content-based automatic minimum.
func flexAutoMinSizeIsZero(overflow string) bool {
	switch overflow {
	case overflowAuto, "scroll", overflowHidden:
		return true
	default:
		return false
	}
}

func (e *engine) flexSpecifiedHeightSuggestion(style ResolvedStyle, baseH, mainSize, padV float64) float64 {
	switch {
	case style.HeightPercent >= 0 && mainSize >= 0:
		return e.flexBoxSized(style, mainSize*style.HeightPercent/oneHundred, padV)
	case style.Height >= 0:
		return e.flexBoxSized(style, e.scalePt(style.Height), padV)
	case baseH > 0:
		return baseH
	}

	return -1
}

//nolint:cyclop,wsl // column flow combines wrapping, sizing, and placement
func (e *engine) flowFlexColumn(
	parent *box, kids []*html.Node, style ResolvedStyle,
	contentW, contentX, topY, curY, gap, crossGap float64,
) float64 {
	contentH := resolveFlexColumnContentHeight(style, e)
	items := e.flexColumnItems(kids, contentW, contentH)

	if len(items) == 0 {
		return curY
	}
	if style.FlexWrap == fxWrap || style.FlexWrap == fxWrapRev {
		return e.flowFlexColumnWrapped(parent, style, items, contentW, contentX, topY, curY, gap, crossGap, contentH)
	}

	if style.FlexDirection == fxColRev {
		slices.Reverse(items)
	}

	heights := e.flexColumnHeights(items, contentH, gap)

	gaps := gap * float64(len(items)-1)
	if gaps < 0 {
		gaps = 0
	}

	sumH := 0.0
	for idx, h := range heights {
		sumH += h + flexColumnMainMargins(e, items[idx])
	}

	startY, justifyGap := justifyColumnStart(flexMainJustify(style), contentH, curY, sumH+gaps, sumH, gap, len(items))
	if style.FlexDirection == fxColRev && flexStartJustify(flexMainJustify(style)) &&
		contentH >= 0 && !flexColumnHasAutoMargins(items, e) {
		startY = curY + contentH - sumH - gaps
	}

	endY := e.buildColumnItems(parent, style, items, heights, contentW, contentX, topY, curY, startY, justifyGap, contentH)

	if contentH >= 0 && endY < curY+contentH {
		return curY + contentH
	}

	return endY
}

// applyRelativeOffset shifts a position:relative box and its ops by top/left
// (right/bottom when the corresponding auto flags are set). position:sticky
// uses tagSticky + applyStickyPrint instead (print scrollport clamp).
func (e *engine) applyRelativeOffset(boxNode *box) {
	if boxNode == nil || boxNode.style.Position != "relative" {
		return
	}

	sty := boxNode.style
	deltaX, deltaY := 0.0, 0.0

	if !sty.LeftAuto {
		deltaX = e.scalePt(sty.Left)
	} else if !sty.RightAuto {
		deltaX = -e.scalePt(sty.Right)
	}

	if !sty.TopAuto {
		deltaY = e.scalePt(sty.Top)
	} else if !sty.BottomAuto {
		deltaY = -e.scalePt(sty.Bottom)
	}

	if deltaX == 0 && deltaY == 0 {
		return
	}

	boxNode.x += deltaX
	boxNode.y += deltaY
	e.shiftBoxOps(boxNode, deltaX, deltaY)
}
