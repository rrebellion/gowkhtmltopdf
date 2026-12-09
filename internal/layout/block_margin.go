package layout

import "strings"

func (s *ResolvedStyle) setMarginLeft(value string, fontSize, viewportW float64) {
	s.MarginLeft, s.MarginLeftAuto = marginLenAuto(value, fontSize, viewportW)
	s.MarginLeftExpr = percentageMarginExpr(value)
}

func (s *ResolvedStyle) setMarginRight(value string, fontSize, viewportW float64) {
	s.MarginRight, s.MarginRightAuto = marginLenAuto(value, fontSize, viewportW)
	s.MarginRightExpr = percentageMarginExpr(value)
}

func percentageMarginExpr(value string) string {
	if strings.Contains(value, "%") {
		return value
	}

	return ""
}

// resolveBlockMargins updates only the layout-local style copy. Keeping the
// expression on the shared cascade style lets the same node be measured at
// several widths without retaining a previous parent's geometry.
func resolveBlockMargins(eng *engine, style *ResolvedStyle, availW float64) {
	scale := eng.scalePt(1)
	if scale <= 0 {
		return
	}

	containingW := availW / scale
	if style.MarginLeftExpr != "" {
		style.MarginLeft = marginLen(style.MarginLeftExpr, style.FontSize, containingW)
	}

	if style.MarginRightExpr != "" {
		style.MarginRight = marginLen(style.MarginRightExpr, style.FontSize, containingW)
	}
}
