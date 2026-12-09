package convert

// WebKit's PrintContext begins layout at 1.25 times the printable width,
// even when content does not overflow. Scaling CSS lengths by its reciprocal
// gives the same layout budget while keeping canvas coordinates in PDF points.
// Source: wkhtmltopdf/qt, Source/WebCore/page/PrintContext.cpp,
// printingMinimumShrinkFactor and PrintContext::begin.
const printingMinimumShrinkFactor = 1.25

func printLayoutZoom(zoom float64, smartShrinking bool) float64 {
	if !smartShrinking {
		return zoom
	}

	if zoom == 0 {
		zoom = 1
	}

	return zoom / printingMinimumShrinkFactor
}
