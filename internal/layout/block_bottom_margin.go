package layout

import (
	"strings"

	"github.com/rrebellion/gowkhtmltopdf/internal/html"
)

// childBottomMarginCanCollapse reports whether the last child's bottom
// margin can leave this block rather than contributing to its used height.
func (e *engine) childBottomMarginCanCollapse(node *html.Node, style ResolvedStyle) bool {
	if !isCollapsibleBlockDisplay(style.Display) {
		return false
	}

	if hasBottomMarginCollapseBoundary(style) {
		return false
	}

	// A flex/grid item establishes an independent formatting context even
	// when its own display is block.
	if node != nil && node.Parent != nil {
		if parentStyle := e.stylePtr(node.Parent); parentStyle != nil &&
			isFlexOrGridDisplay(parentStyle.Display) {
			return false
		}
	}

	return true
}

func isCollapsibleBlockDisplay(display string) bool {
	return display == displayBlock || display == displayListItem
}

func hasBottomMarginCollapseBoundary(style ResolvedStyle) bool {
	return hasBottomEdgeBoundary(style) || hasSizeOrFormattingBoundary(style) ||
		hasPositionOrColumnBoundary(style)
}

func hasBottomEdgeBoundary(style ResolvedStyle) bool {
	return style.PaddingBottom > 0 || style.BorderBottom.Width > 0
}

func hasSizeOrFormattingBoundary(style ResolvedStyle) bool {
	return style.Height >= 0 || style.HeightPercent >= 0 ||
		style.MinHeight > 0 || style.MinHeightPercent > 0 ||
		establishesBFC(style) || containsLayout(style) || containsSize(style)
}

func hasPositionOrColumnBoundary(style ResolvedStyle) bool {
	return style.Position == positionAbsolute || style.Position == positionFixed ||
		style.ColumnCount > 0 || style.ColumnWidth >= 0
}

// collapsedBlockBottomMargin carries the last in-flow child's margin
// through auto-height wrappers. Their flow height excludes that margin, so
// returning only the wrapper's own margin would silently lose it.
func (e *engine) collapsedBlockBottomMargin(node *html.Node, style ResolvedStyle) float64 {
	margin := e.scalePt(style.MarginBottom)
	if e.emptyBlockMarginsCollapse(node, style) {
		return collapseMargins(e.scalePt(style.MarginTop), margin)
	}

	if !canPassChildBottomMargin(e, node, style) {
		return margin
	}
	child := lastInFlowChild(e, node)

	if child == nil {
		return margin
	}

	childStyle := e.stylePtr(child)
	// Text or an inline run after the last block separates its margin
	// from the parent's bottom edge.
	if child.Type != html.ElementNode || childStyle == nil || e.isInlineChild(child) {
		return margin
	}

	return collapseMargins(margin, e.collapsedBlockBottomMargin(child, *childStyle))
}

func lastInFlowChild(e *engine, node *html.Node) *html.Node {
	children := node.Children
	for idx := len(children) - 1; idx >= 0; idx-- {
		child := children[idx]
		childStyle := e.stylePtr(child)

		if child.Type == html.CommentNode || isSkippableFlowNode(child, childStyle) ||
			isOutOfFlowNode(child, childStyle) || isFlowFloat(child, childStyle) {
			continue
		}

		return child
	}

	return nil
}

func canPassChildBottomMargin(e *engine, node *html.Node, style ResolvedStyle) bool {
	return node != nil && e.childBottomMarginCanCollapse(node, style) &&
		!marginTrimTrimsBlockEnd(style.MarginTrim)
}

// emptyBlockMarginsCollapse identifies empty normal-flow blocks whose top
// and bottom nonnegative margins touch. Padding, borders, a height, or a
// formatting-context boundary separates them. Signed-margin chains and
// nonempty blocks keep their existing margin path.
func (e *engine) emptyBlockMarginsCollapse(node *html.Node, style ResolvedStyle) bool {
	if !isEmptyMarginCollapseCandidate(e, node, style) {
		return false
	}
	children := node.Children

	for _, child := range children {
		if child.Type == html.CommentNode {
			continue
		}

		if child.Type != html.TextNode || strings.TrimSpace(child.Text) != "" ||
			(style.WhiteSpace != initialLetterNormal && style.WhiteSpace != cssWhiteSpaceNowrap) {
			return false
		}
	}

	return true
}

func isEmptyMarginCollapseCandidate(e *engine, node *html.Node, style ResolvedStyle) bool {
	return node != nil && style.Display == displayBlock &&
		style.MarginTop >= 0 && style.MarginBottom >= 0 &&
		e.childBottomMarginCanCollapse(node, style) &&
		style.Clear == cssDisplayNone && style.PaddingTop <= 0 &&
		style.BorderTop.Width <= 0 &&
		!marginTrimTrimsBlockStart(style.MarginTrim) &&
		!marginTrimTrimsBlockEnd(style.MarginTrim)
}
