package layout

import "github.com/rrebellion/gowkhtmltopdf/internal/html"

// resolveBlockWidth computes a block's used border-box width and the scaled
// left margin. Horizontal auto margins center (or push) a definite-width box.
func resolveBlockWidth(eng *engine, node *html.Node, style *ResolvedStyle, availW float64) (float64, float64) {
	resolveBlockMargins(eng, style, availW)
	margR := eng.scalePt(style.MarginRight)
	margL := eng.scalePt(style.MarginLeft)
	// Default: fill remaining width after horizontal margins.
	width := availW - margL - margR
	if width < 0 {
		width = 0
	}

	definiteW, intrinsicW := resolveDefiniteWidth(eng, node, style, availW, &width)
	// content-box (default): specified width is the content width, so the
	// border box grows by horizontal padding + border. border-box: specified
	// width already is the border-box size.
	if definiteW && !intrinsicW && style.BoxSizing != borderBox {
		width += style.horizontalChrome(eng)
	}

	width, definiteW = resolveConstrainedBlockWidth(eng, style, availW, width, definiteW)
	margL = resolveAutoMargins(style, definiteW, width, availW, margL, margR)

	return width, margL
}

// resolveAutoMargins centers (or pushes) a definite-width block via auto
// horizontal margins (CSS2.1 §10.3.3).
func resolveAutoMargins(style *ResolvedStyle, definiteW bool, width, availW, margL, margR float64) float64 {
	if definiteW && (style.MarginLeftAuto || style.MarginRightAuto) {
		free := availW - width
		if free < 0 {
			free = 0
		}

		switch {
		case style.MarginLeftAuto && style.MarginRightAuto:
			margL = free / two
		case style.MarginLeftAuto:
			margL = free - margR
			if margL < 0 {
				margL = 0
			}
		}
	}

	return margL
}
