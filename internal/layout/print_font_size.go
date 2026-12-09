package layout

import (
	"math"

	"github.com/rrebellion/gowkhtmltopdf/internal/pdf"
)

// textFontSize is shared by measurement, line metrics and text painting.
// Qt rounds the requested pixel size before print zoom, not after it.
// Keep loaded fonts and screen rendering on their fractional-size path.
func (e *engine) textFontSize(style *ResolvedStyle) float64 {
	face := e.faceFor(style)

	return e.printFontSize(usedFontSize(style, face), face) * e.scale
}

func (e *engine) printFontSize(size float64, face *pdf.Font) float64 {
	if e.opts.Media == "print" && e.bundledSansFace(face) {
		const pixelPt = 72.0 / 96.0
		size = math.Round(size/pixelPt) * pixelPt
	}

	return size
}

func (e *engine) bundledSansFace(face *pdf.Font) bool {
	if e.faces == nil || face == nil {
		return false
	}

	return face == e.faces.Regular || face == e.faces.Bold ||
		face == e.faces.Italic || face == e.faces.BoldItalic
}
