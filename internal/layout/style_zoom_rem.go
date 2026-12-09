package layout

import (
	"regexp"
	"strconv"
	"strings"
)

var bodyZoomRemDimension = regexp.MustCompile(`(?i)[+-]?(?:[0-9]+(?:\.[0-9]*)?|\.[0-9]+)(?:e[+-]?[0-9]+)?rem`)

// bodyZoomRemGeometry keeps rem box lengths tied to the html font, rather
// than multiplying them by body zoom again at layout time. Legacy WebKit's
// CSSPrimitiveValue::computeLengthDouble skips its zoom multiplier for REMS.
// Font sizes use a separate path and still receive the body's font zoom.
//
//nolint:cyclop // Parsing and replacing rem dimensions requires preserving token boundaries.
func bodyZoomRemGeometry(prop, value string, ctx *styleContext) string {
	if ctx == nil || ctx.bodyZoom <= 0 || ctx.bodyZoom == 1 ||
		!isRemGeometryProperty(prop) || !strings.Contains(strings.ToLower(value), "rem") ||
		strings.ContainsAny(value, `"'`) {
		return value
	}
	rootSize := ctx.remBase

	if rootSize <= 0 {
		rootSize = pxToPt(defaultRootFontPx)
	}
	matches := bodyZoomRemDimension.FindAllStringIndex(value, -1)
	var out strings.Builder
	last := 0

	for _, match := range matches {
		start, end := match[0], match[1]
		if start > 0 && (isIdentCont(value[start-1]) || value[start-1] == '.') ||
			end < len(value) && isIdentCont(value[end]) {
			continue
		}
		number, err := strconv.ParseFloat(value[start:end-3], 64)

		if err != nil {
			continue
		}

		out.WriteString(value[last:start])
		out.WriteString(strconv.FormatFloat(number*rootSize/ctx.bodyZoom, 'g', -1, 64))
		out.WriteString("pt")
		last = end
	}

	if last == 0 {
		return value
	}

	out.WriteString(value[last:])

	return out.String()
}

func isRemGeometryProperty(prop string) bool {
	if strings.HasPrefix(prop, "margin") || strings.HasPrefix(prop, "padding") {
		return true
	}

	switch prop {
	case "width", "height", "min-width", "max-width", "min-height", "max-height",
		"inline-size", "block-size", "min-inline-size", "max-inline-size",
		"min-block-size", "max-block-size", "line-height", "top", "right",
		"bottom", "left", "inset", "inset-block", "inset-inline",
		"inset-block-start", "inset-block-end", "inset-inline-start", "inset-inline-end",
		"gap", "row-gap", "column-gap", "flex-basis":
		return true
	default:
		return false
	}
}
