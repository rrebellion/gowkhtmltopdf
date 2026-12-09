// Package svg provides SVG-as-image rasterization for <img src="*.svg">.
// Sole path: github.com/tdewolff/canvas (ParseSVG + rasterizer), which
// handles complex wiki logos (gradients, groups, clipPaths, arcs).
// On canvas failure, Rasterize returns a non-nil error and empty PNG
// (nil bytes, zero size); there is no in-tree fallback rasterizer and
// no ImageMagick/convert shell path.
//
// ponytail: canvas is sole SVG raster path; no second in-tree rasterizer.
package svg

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"io"
	"math"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"github.com/tdewolff/canvas"
	"github.com/tdewolff/canvas/renderers/rasterizer"
)

const (
	cssDPI           = 96.0
	mmPerInch        = 25.4
	viewBoxNumParts  = 4
	viewBoxWidthIdx  = 2
	viewBoxHeightIdx = 3
	maxSVGBytes      = 32 << 20
	maxSVGProbeBytes = 4096
	alignSplit       = 2
)

// Static errors returned by Rasterize; callers can match with errors.Is.
var (
	errNotSVG          = errors.New("svg: not SVG")
	errCanvasEmptySize = errors.New("svg canvas: empty size")
	errCanvasPanic     = errors.New("svg canvas: panic")
	errCanvasZeroPixel = errors.New("svg canvas: zero pixel size")
	errSVGTooLarge     = errors.New("svg: input exceeds byte limit")

	// canvasMu serializes calls to tdewolff/canvas, which uses mutable package-level
	// globals in its path intersection algorithms (bentleyOttmann in path_intersection.go).
	canvasMu sync.Mutex //nolint:gochecknoglobals // guards non-thread-safe tdewolff/canvas package globals
)

// Rasterize decodes SVG XML into a PNG image via tdewolff/canvas only. The
// returned width and height are the encoded PNG's pixel dimensions, including
// supersampling. Callers must resolve CSS layout dimensions separately.
// maxSide caps the longer edge in pixels (default 512).
// On failure (not SVG, parse/draw error, empty size, or canvas panic),
// returns err with nil pngBytes and zero w/h - callers must treat error
// as "no image". There is no second rasterizer or shell fallback.
func Rasterize(data []byte, maxSide int) ([]byte, int, int, error) {
	if len(data) > maxSVGBytes {
		return nil, 0, 0, fmt.Errorf("%w: %d bytes, limit %d", errSVGTooLarge, len(data), maxSVGBytes)
	}

	if maxSide <= 0 {
		maxSide = 512
	}

	if !looksLikeSVG(data) {
		return nil, 0, 0, errNotSVG
	}

	return rasterizeCanvas(data, maxSide)
}

// rasterizeCanvas uses tdewolff/canvas to parse SVG and rasterize to PNG.
// Canvas stores sizes in millimeters (unitless root width/height may be
// treated as mm). We pick resolution so the longer edge is the SVG's
// viewBox/width/height in CSS pixels (capped by maxSide), matching layout's
// 96dpi intrinsic-size model.
//
// Canvas can panic on some malformed paths; recover turns that into a
// clean error so <img src="bad.svg"> does not crash the converter.
const (
	printSuperSample  = 4.0
	minSuperSampleDim = 256
)

func dpmmScaleFactor(targetW, targetH, maxSide int) float64 {
	maxDim := math.Max(float64(targetW), float64(targetH))
	if maxDim <= 0 || maxDim >= minSuperSampleDim {
		return 1.0
	}

	scale := math.Min(printSuperSample, float64(maxSide)/maxDim)
	if scale < 1.0 {
		return 1.0
	}

	return scale
}

//nolint:nonamedreturns,cyclop // defer-recover must override the result values; SVG raster has inherent branches
func rasterizeCanvas(data []byte, maxSide int) (pngBytes []byte, w, h int, err error) {
	canvasMu.Lock()
	defer canvasMu.Unlock()

	defer func() {
		if r := recover(); r != nil {
			pngBytes, w, h = nil, 0, 0
			err = fmt.Errorf("%w: %v", errCanvasPanic, r)
		}
	}()

	targetW, targetH := svgCSSPixelSize(data, maxSide)
	originalViewBox, hasOriginalViewBox := rootSVGViewBox(data)
	data = normalizePositiveViewBoxOrigin(data)
	svgCanvas, err := canvas.ParseSVG(bytes.NewReader(data))

	if err != nil {
		return nil, 0, 0, fmt.Errorf("svg canvas: %w", err)
	}

	canvasW, canvasH := svgCanvas.Size()
	// NaN fails <= 0, so both non-finite and non-positive sizes must be
	// rejected explicitly before they reach the rasterizer.
	if canvasW <= 0 || canvasH <= 0 ||
		math.IsNaN(canvasW) || math.IsNaN(canvasH) ||
		math.IsInf(canvasW, 0) || math.IsInf(canvasH, 0) {
		return nil, 0, 0, errCanvasEmptySize
	}

	// Intrinsic CSS-pixel size from the original viewBox / width / height
	// attributes; normalization above only changes the canvas clipping region.
	dpmm := canvasDPMM(canvasW, canvasH, targetW, targetH) * dpmmScaleFactor(targetW, targetH, maxSide)

	img := image.Image(rasterizer.Draw(svgCanvas, canvas.DPMM(dpmm), nil))
	img = applySVGAspectRatio(img, data, targetW, targetH, originalViewBox, hasOriginalViewBox)
	bounds := img.Bounds()

	pixW, pixH := bounds.Dx(), bounds.Dy()
	if pixW < 1 || pixH < 1 {
		return nil, 0, 0, errCanvasZeroPixel
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, 0, 0, fmt.Errorf("svg canvas: encode: %w", err)
	}

	return buf.Bytes(), pixW, pixH, nil
}

// applySVGAspectRatio corrects canvas' non-uniform root viewBox scaling to
// match SVG's default preserveAspectRatio="xMidYMid meet" behavior.
//
//nolint:cyclop // Each branch corresponds to a distinct SVG preserveAspectRatio rule.
func applySVGAspectRatio(
	src image.Image, data []byte, targetW, targetH int, originalViewBox svgViewBox, hasOriginalViewBox bool,
) image.Image {
	viewBox, ok := rootSVGViewBox(data)
	if !ok {
		return src
	}
	viewW, viewH := viewBox.width, viewBox.height

	if viewW <= 0 || viewH <= 0 || targetW <= 0 || targetH <= 0 {
		return src
	}

	aspect := svgPreserveAspectRatio(data)
	if aspect == "none" {
		return src
	}
	fitViewBox := viewBox

	if hasOriginalViewBox {
		fitViewBox = originalViewBox
	}
	fit := math.Min(float64(targetW)/fitViewBox.width, float64(targetH)/fitViewBox.height)
	drawW := int(math.Round(float64(src.Bounds().Dx()) * viewW * fit / float64(targetW)))
	drawH := int(math.Round(float64(src.Bounds().Dy()) * viewH * fit / float64(targetH)))

	if drawW < 1 || drawH < 1 || (drawW == targetW && drawH == targetH) {
		return src
	}

	if drawW > src.Bounds().Dx() {
		drawW = src.Bounds().Dx()
	}

	if drawH > src.Bounds().Dy() {
		drawH = src.Bounds().Dy()
	}
	resized := resizeSVGImage(src, drawW, drawH)
	canvas := image.NewNRGBA(image.Rect(0, 0, src.Bounds().Dx(), src.Bounds().Dy()))
	// Expansion lets canvas rasterize paths outside the declared viewBox.
	// Keep the original viewBox's scale and alignment, then translate the
	// expanded pixels by the viewBox-origin delta. This preserves overflow
	// without centering the expanded bounds and inventing extra blank space.
	if !hasOriginalViewBox {
		originalViewBox = viewBox
	}
	spare := float64(targetW) - originalViewBox.width*fit
	xLogical := svgHorizontalAlignOffset(aspect, spare) +
		(viewBox.minX-originalViewBox.minX)*fit
	x := int(math.Round(xLogical * float64(canvas.Bounds().Dx()) / float64(targetW)))
	yLogical := svgVerticalAlignOffset(aspect, float64(targetH)-originalViewBox.height*fit) +
		(viewBox.minY-originalViewBox.minY)*fit
	y := int(math.Round(yLogical * float64(canvas.Bounds().Dy()) / float64(targetH)))
	draw.Draw(canvas, image.Rect(x, y, x+drawW, y+drawH), resized, resized.Bounds().Min, draw.Over)

	return canvas
}

func svgHorizontalAlignOffset(aspect string, spare float64) float64 {
	if strings.Contains(aspect, "xMax") {
		return spare
	}

	if strings.Contains(aspect, "xMid") || strings.TrimSpace(aspect) == "" {
		return spare / alignSplit
	}

	return 0
}

func svgVerticalAlignOffset(aspect string, spare float64) float64 {
	if strings.Contains(aspect, "YMax") {
		return spare
	}

	if strings.Contains(aspect, "YMid") || strings.TrimSpace(aspect) == "" {
		return spare / alignSplit
	}

	return 0
}

func resizeSVGImage(src image.Image, width, height int) image.Image {
	dst := image.NewNRGBA(image.Rect(0, 0, width, height))
	srcBounds := src.Bounds()

	for pixelY := range height {
		sourceY := srcBounds.Min.Y + pixelY*srcBounds.Dy()/height

		for pixelX := range width {
			sourceX := srcBounds.Min.X + pixelX*srcBounds.Dx()/width
			dst.Set(pixelX, pixelY, src.At(sourceX, sourceY))
		}
	}

	return dst
}

type svgViewBox struct {
	minX, minY float64
	width      float64
	height     float64
}

func rootSVGViewBox(data []byte) (svgViewBox, bool) {
	var empty svgViewBox

	dec := xml.NewDecoder(bytes.NewReader(data))
	dec.Strict = false

	for {
		tok, err := dec.Token()
		if err != nil {
			return empty, false
		}
		element, ok := tok.(xml.StartElement)

		if !ok || !strings.EqualFold(element.Name.Local, "svg") {
			continue
		}

		for _, attr := range element.Attr {
			if strings.EqualFold(attr.Name.Local, "viewBox") {
				parts := splitNums(attr.Value)
				if len(parts) >= viewBoxNumParts {
					return svgViewBox{
						minX: parts[0], minY: parts[1], width: parts[2], height: parts[3],
					}, true
				}
			}
		}

		return empty, false
	}
}

func svgPreserveAspectRatio(data []byte) string {
	dec := xml.NewDecoder(bytes.NewReader(data))
	dec.Strict = false

	for {
		tok, err := dec.Token()
		if err != nil {
			return "xMidYMid"
		}
		element, ok := tok.(xml.StartElement)

		if !ok || !strings.EqualFold(element.Name.Local, "svg") {
			continue
		}

		for _, attr := range element.Attr {
			if strings.EqualFold(attr.Name.Local, "preserveAspectRatio") {
				value := strings.TrimSpace(attr.Value)
				if strings.HasPrefix(value, "none") {
					return "none"
				}

				return value
			}
		}

		return "xMidYMid"
	}
}

// normalizePositiveViewBoxOrigin keeps overflow content that starts at the
// document origin. Some inline bank logos declare a viewBox beginning at x=180
// while their paths still occupy x=0..180; canvas correctly clips that content
// according to the declared viewBox, unlike the browser renderer used by the
// reference PDF. The viewport dimensions remain width/height attributes.
//
//nolint:cyclop // Validation and normalization branches preserve SVG overflow geometry.
func normalizePositiveViewBoxOrigin(data []byte) []byte {
	match := svgViewBoxRE.FindSubmatchIndex(data)
	if len(match) != viewBoxNumParts {
		return data
	}

	view := splitNums(string(data[match[2]:match[3]]))
	if len(view) < viewBoxNumParts || view[viewBoxWidthIdx] <= 0 || view[viewBoxHeightIdx] <= 0 {
		return data
	}

	content, ok := svgContentBounds(data)
	if !ok || content[2] <= content[0] || content[3] <= content[1] {
		return data
	}

	viewMaxX, viewMaxY := view[0]+view[viewBoxWidthIdx], view[1]+view[viewBoxHeightIdx]
	if content[0] >= view[0] && content[1] >= view[1] &&
		content[2] <= viewMaxX && content[3] <= viewMaxY {
		return data
	}

	// Expand the raster clipping bounds to include overflow. applySVGAspectRatio
	// uses the original viewBox for scale and alignment, so this expanded box
	// does not shrink or recenter the authored artwork.
	minX := math.Min(view[0], content[0])
	minY := math.Min(view[1], content[1])
	maxX := math.Max(viewMaxX, content[2])
	maxY := math.Max(viewMaxY, content[3])
	replacement := fmt.Sprintf("%g %g %g %g", minX, minY, maxX-minX, maxY-minY)
	out := make([]byte, 0, len(data)+len(replacement))
	out = append(out, data[:match[2]]...)
	out = append(out, replacement...)
	out = append(out, data[match[3]:]...)

	return out
}

var svgViewBoxRE = regexp.MustCompile(`(?i)viewbox\s*=\s*["']([^"']+)["']`)

var svgPathDataRE = regexp.MustCompile(`(?i)\bd\s*=\s*["']([^"']+)["']`)

func svgContentBounds(data []byte) ([4]float64, bool) {
	var bounds [4]float64
	found := false

	for _, match := range svgPathDataRE.FindAllSubmatch(data, -1) {
		path, err := canvas.ParseSVGPath(string(match[1]))
		if err != nil || path == nil {
			continue
		}
		pathBounds := path.FastBounds()

		if pathBounds.Empty() {
			continue
		}

		if !found {
			bounds = [4]float64{pathBounds.X0, pathBounds.Y0, pathBounds.X1, pathBounds.Y1}
			found = true

			continue
		}
		bounds[0] = math.Min(bounds[0], pathBounds.X0)
		bounds[1] = math.Min(bounds[1], pathBounds.Y0)
		bounds[2] = math.Max(bounds[2], pathBounds.X1)
		bounds[3] = math.Max(bounds[3], pathBounds.Y1)
	}

	return bounds, found
}

// canvasDPMM maps the canvas mm size to the target CSS-pixel size: it picks
// the resolution that keeps the longer edge within target, defaulting to CSS
// 96dpi when the mapping is degenerate.
func canvasDPMM(canvasW, canvasH float64, targetW, targetH int) float64 {
	dpmm := float64(targetW) / canvasW
	if alt := float64(targetH) / canvasH; alt > 0 && (dpmm <= 0 || math.Abs(alt-dpmm) > 1e-6) {
		// Prefer the resolution that keeps the longer edge within target.
		if float64(targetW) >= float64(targetH) {
			dpmm = float64(targetW) / canvasW
		} else {
			dpmm = float64(targetH) / canvasH
		}
	}

	if dpmm <= 0 {
		dpmm = cssDPI / mmPerInch
	}

	return dpmm
}

// svgCSSPixelSize returns the target raster size in CSS pixels (capped by
// maxSide), derived from the root SVG viewBox or width/height attributes.
// Only the root element is scanned; no shape parsing.
//
//nolint:cyclop,mnd // pixel size scaling with bounds check
func svgCSSPixelSize(data []byte, maxSide int) (int, int) {
	viewW, viewH := rootSVGSize(data)
	if math.IsNaN(viewW) || math.IsInf(viewW, 0) || viewW <= 0 {
		viewW = 100
	}

	if math.IsNaN(viewH) || math.IsInf(viewH, 0) || viewH <= 0 {
		viewH = 100
	}

	if maxSide <= 0 {
		maxSide = 512
	} else if maxSide > 4096 {
		maxSide = 4096
	}

	scale := 1.0
	if viewW > float64(maxSide) || viewH > float64(maxSide) {
		scale = float64(maxSide) / math.Max(viewW, viewH)
	}

	pixW := int(math.Ceil(viewW * scale))
	pixH := int(math.Ceil(viewH * scale))

	if pixW < 1 {
		pixW = 1
	} else if pixW > maxSide {
		pixW = maxSide
	}

	if pixH < 1 {
		pixH = 1
	} else if pixH > maxSide {
		pixH = maxSide
	}

	return pixW, pixH
}

// rootSVGSize reads viewBox / width / height from the first <svg> start tag.
func rootSVGSize(data []byte) (float64, float64) {
	dec := xml.NewDecoder(bytes.NewReader(data))
	dec.Strict = false
	dec.AutoClose = xml.HTMLAutoClose
	dec.Entity = xml.HTMLEntity

	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			break
		}

		if err != nil {
			return 0, 0
		}

		elem, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}

		if strings.ToLower(elem.Name.Local) != "svg" {
			continue
		}

		return svgSizeAttrs(elem)
	}

	return 0, 0
}

// svgSizeAttrs derives the intrinsic size from one root SVG element: the
// viewBox wins, falling back to width/height attributes (in CSS pixels).
//
//nolint:cyclop,nestif // Resolves the SVG viewBox first, then independently falls back to dimensions.
func svgSizeAttrs(elem xml.StartElement) (float64, float64) {
	attrs := map[string]string{}
	for _, a := range elem.Attr {
		attrs[strings.ToLower(a.Name.Local)] = a.Value
	}

	width := parseLen(attrs["width"], 0)
	height := parseLen(attrs["height"], 0)

	sizeW, sizeH := width, height

	if vb := attrs["viewbox"]; vb != "" {
		parts := splitNums(vb)
		if len(parts) >= viewBoxNumParts {
			viewW, viewH := parts[2], parts[3]
			if viewW > 0 && viewH > 0 {
				if width > 0 && height <= 0 {
					height = width * viewH / viewW
				}

				if height > 0 && width <= 0 {
					width = height * viewW / viewH
				}

				if width > 0 && height > 0 {
					sizeW, sizeH = width, height
				} else {
					sizeW, sizeH = viewW, viewH
				}
			}
		}
	}

	if sizeW <= 0 {
		sizeW = width
	}

	if sizeH <= 0 {
		sizeH = height
	}

	return sizeW, sizeH
}

func looksLikeSVG(data []byte) bool {
	if len(data) > maxSVGProbeBytes {
		data = data[:maxSVGProbeBytes]
	}

	data = bytes.TrimSpace(data)
	if bytes.HasPrefix(data, []byte("\xef\xbb\xbf")) {
		data = bytes.TrimSpace(data[3:])
	}

	if len(data) >= 5 && bytes.EqualFold(data[:5], []byte("<?xml")) {
		return true
	}

	return bytesContainsFold(data, []byte("<svg"))
}

func bytesContainsFold(data, needle []byte) bool {
	if len(needle) == 0 {
		return true
	}

	for idx := 0; idx+len(needle) <= len(data); idx++ {
		if bytes.EqualFold(data[idx:idx+len(needle)], needle) {
			return true
		}
	}

	return false
}

func parseLen(raw string, def float64) float64 {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return def
	}

	raw = strings.TrimSuffix(raw, "px")
	raw = strings.TrimSuffix(raw, "pt")

	f, err := strconv.ParseFloat(strings.TrimSpace(raw), 64)
	if err != nil {
		return def
	}

	return f
}

func splitNums(s string) []float64 {
	s = strings.ReplaceAll(s, ",", " ")

	var out []float64

	for _, p := range strings.Fields(s) {
		f, err := strconv.ParseFloat(p, 64)
		if err == nil {
			out = append(out, f)
		}
	}

	return out
}
