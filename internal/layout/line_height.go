package layout

import "github.com/rrebellion/gowkhtmltopdf/internal/pdf"

// The Helvetica faces used by the Qt reference share these hhea metrics.
// Apply them only to the bundled sans substitute, not to loaded CSS fonts.
const (
	qtSansUnitsPerEm = 2048
	qtSansAscent     = 1577
	qtSansDescent    = 471
	halfMetric       = 2
)

// lineHeightOf resolves normal line-height from the selected face's metrics.
// Values are unscaled CSS points, like FontSize.
func (e *engine) lineHeightOf(style *ResolvedStyle) float64 {
	if style == nil {
		return 0
	}

	var lineHeight float64
	if style.LineHeight > 0 {
		lineHeight = style.LineHeight
	} else {
		scale := e.scale
		if scale <= 0 {
			scale = 1
		}
		face := e.faceFor(style)
		size := e.printFontSize(usedFontSize(style, face), face) * scale
		ascent, descent := e.normalFontMetrics(face, size)
		lineHeight = (ascent + descent) / scale
	}

	lineScale := style.LineHeightScale
	if lineScale <= 0 {
		lineScale = 1
	}

	return lineHeight * lineScale
}

// normalFontMetrics includes half the font's line gap above and below the
// baseline, matching WebKit's font-driven normal line spacing.
func (e *engine) normalFontMetrics(face *pdf.Font, size float64) (float64, float64) {
	if face == nil || face.UnitsPerEm() <= 0 {
		return size * fallbackAscentRatio, size * fallbackDescentRatio
	}

	if e.faces != nil {
		switch face {
		case e.faces.Regular, e.faces.Bold, e.faces.Italic, e.faces.BoldItalic:
			return size * qtSansAscent / qtSansUnitsPerEm,
				size * qtSansDescent / qtSansUnitsPerEm
		}
	}

	upm := float64(face.UnitsPerEm())
	ascent := float64(face.Ascent()) * size / upm
	descent := float64(-face.Descent()) * size / upm
	// A negative platform leading must not make the line smaller than its
	// ascent and descent, as in SimpleFontDataQt::platformInit.
	gap := max(0, float64(face.LineGap())) * size / upm / halfMetric
	metrics := ascent + descent + halfMetric*gap

	if metrics > size && metrics > 0 {
		scale := size / metrics
		ascent *= scale
		descent *= scale
		gap *= scale
	}

	return ascent + gap, descent + gap
}
