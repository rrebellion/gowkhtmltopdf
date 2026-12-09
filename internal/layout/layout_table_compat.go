package layout

import "github.com/rrebellion/gowkhtmltopdf/internal/html"

// legacyFlexTable preserves wkhtmltopdf's table layout for structured HTML
// tables whose modern display:flex declaration old WebKit ignores. Ordinary
// flex containers and explicit legacy -webkit-box layout are unaffected.
func legacyFlexTable(node *html.Node, style ResolvedStyle) bool {
	if node.Name != displayTable || style.Display != displayFlex || style.IsWebkitBox {
		return false
	}

	for _, child := range node.Children {
		if child.Type != html.ElementNode {
			continue
		}

		switch child.Name {
		case htmlThead, htmlTbody, htmlTfoot, "tr":
			return true
		}
	}

	return false
}

// legacyFlexTablePart recognizes table rows and cells whose flex declaration
// old WebKit ignored in favor of the element's native table display.
func legacyFlexTablePart(node *html.Node, style *ResolvedStyle, name string) bool {
	if node == nil || style == nil || style.Display != displayFlex {
		return false
	}

	if node.Name != name {
		return false
	}

	for parent := node.Parent; parent != nil; parent = parent.Parent {
		if parent.Name == displayTable {
			return true
		}
	}

	return false
}

// legacyFlexCellContentBox preserves horizontal margins from CSS that marks a
// table cell display:flex. The table compatibility path keeps the cell in the
// table grid, but those margins still inset its flex content.
func (e *engine) legacyFlexCellContentBox(
	node *html.Node, style *ResolvedStyle, x, width float64,
) (float64, float64) {
	contentX, contentW := e.contentBox(x, width, style)
	if !legacyFlexTablePart(node, style, "td") && !legacyFlexTablePart(node, style, "th") {
		return contentX, contentW
	}

	marginLeft := e.scalePt(style.MarginLeft)
	marginRight := e.scalePt(style.MarginRight)
	contentX += marginLeft
	contentW = max(0, contentW-marginLeft-marginRight)

	return contentX, contentW
}

func (e *engine) buildLegacyFlexTable(
	node *html.Node, style ResolvedStyle, availW, x, posY float64,
) *box {
	// Keep the computed style unchanged; only the formatting context differs.
	// buildTable does not place outer margins, whereas buildFlex normally does.
	start := len(e.ops)
	tableBox := e.buildTable(node, style, availW, x, posY)
	marginL := resolveAutoMargins(
		&style, true, tableBox.w, availW,
		e.scalePt(style.MarginLeft), e.scalePt(style.MarginRight),
	)
	tableBox.opStart, tableBox.opEnd = start, len(e.ops)-1
	tableBox.x += marginL
	e.shiftBoxOps(tableBox, marginL, 0)

	return tableBox
}
