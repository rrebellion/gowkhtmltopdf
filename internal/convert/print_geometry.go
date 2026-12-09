package convert

import "math"

// Qt's named paper sizes use whole PDF points. Its 96dpi WebKit view uses
// whole pixels for printer margins and the remaining layout viewport.
// Explicit custom paper and CSS page boxes retain their authored precision.
const printerPixelPt = 72.0 / 96.0

const printerViewportEpsilon = 1e-9

func (g *hfGeom) usePrinterGrid() {
	g.printerGrid = true
	g.pageW = math.Round(g.pageW)
	g.pageH = math.Round(g.pageH)
	g.marginTop = printerMargin(g.marginTop)
	g.marginBottom = printerMargin(g.marginBottom)
	g.marginLeft = printerMargin(g.marginLeft)
	g.marginRight = printerMargin(g.marginRight)
}

func printerMargin(points float64) float64 {
	return math.Round(points/printerPixelPt) * printerPixelPt
}

func printerViewport(points float64) float64 {
	return math.Floor(points/printerPixelPt+printerViewportEpsilon) * printerPixelPt
}
