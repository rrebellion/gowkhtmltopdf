package layout

import "github.com/rrebellion/gowkhtmltopdf/internal/html"

// A min/max constraint that changes an auto width supplies the used width for
// the second horizontal-margin calculation (CSS2.1 section 10.4).
func resolveConstrainedBlockWidth(
	eng *engine, style *ResolvedStyle, availW, width float64, definiteW bool,
) (float64, bool) {
	constrained := clampBlockMinMax(eng, style, availW, width)

	return constrained, definiteW || constrained != width
}

// resolveDefiniteWidth applies the width/width% to *w. Returns false when the
// width resolves to auto (cyclic % honesty: indefinite containing block).
func resolveDefiniteWidth(
	eng *engine, node *html.Node, style *ResolvedStyle, availW float64, width *float64,
) (bool, bool) {
	if isIntrinsicWidth(style.Width) {
		*width = eng.flexIntrinsicWidth(node, *style, style.Width == widthMinContent)

		return true, true
	}

	definiteW := style.Width >= 0 || style.WidthPercent >= 0

	switch {
	case style.WidthPercent >= 0:
		// Cyclic % honesty: indefinite containing block → treat as auto.
		if availW > 0 && availW < 1e12 {
			*width = availW * style.WidthPercent / oneHundred
		} else {
			definiteW = false
		}
	case style.Width >= 0:
		*width = eng.scalePt(style.Width)
	}

	return definiteW, false
}
