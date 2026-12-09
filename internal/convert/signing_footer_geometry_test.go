package convert

import (
	"bytes"
	"math"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

//nolint:cyclop,funlen // One PDF regression checks the related divider, text and image geometry.
func TestSigningHashFooterPDFGeometry(t *testing.T) {
	t.Parallel()

	const hash = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	html := signingFooterHTML()
	start := strings.Index(html, "<span>")
	end := strings.Index(html[start:], "</span>") + start
	html = html[:start] + "<span>" + hash + html[end:]
	html = strings.ReplaceAll(html, "01.01.2000 00:00:00", "02.01.2000 00:00:00")
	html = strings.ReplaceAll(html, `<td style="padding-bottom:0"><div`, "<td style=\"padding-bottom:0\">\n        <div")
	req, _ := newCommand(t, html, "")
	data := runPDF(t, req)

	if !bytes.Contains(data, []byte("/MediaBox [0 0 595 842]")) {
		t.Fatal("named A4 paper does not use Qt's 595 x 842pt geometry")
	}

	textRE := regexp.MustCompile(`(?m)([-\d.]+) ([-\d.]+) Td\n0 Tc\n\(` + hash + `\) Tj`)
	imageRE := regexp.MustCompile(`(?m)84 0 0 18 ([-\d.]+) ([-\d.]+) cm`)
	var line, text, image []string

	streams := pdfContentStreams(data)
	for _, stream := range streams {
		if m := footerLineRE.FindStringSubmatch(stream); len(m) > 0 {
			line = m
		}

		if m := textRE.FindStringSubmatch(stream); len(m) > 0 {
			text = m
		}

		if m := imageRE.FindStringSubmatch(stream); len(m) > 0 {
			image = m
		}
	}

	if line == nil || text == nil || image == nil {
		t.Fatalf("footer operators missing: line=%v text=%v image=%v", line, text, image)
	}

	number := func(s string) float64 {
		t.Helper()
		parsedNumber, err := strconv.ParseFloat(s, 64)

		if err != nil {
			t.Fatal(err)
		}

		return parsedNumber
	}
	dividerX, y1, y2 := number(line[1]), number(line[2]), number(line[4])
	bottom, top := min(y1, y2), max(y1, y2)
	imageX, imageY := number(image[1]), number(image[2])
	hashY := number(text[2])
	t.Logf("divider x=%.3f y=[%.3f,%.3f]; SVG x=%.3f top=%.3f; hash y=%.3f",
		dividerX, bottom, top, imageX, imageY+18, hashY)
	// Wicked's divider is 35 CSS pixels at 0.800223231 print zoom.
	if math.Abs(top-bottom-21.00586) > 0.12 {
		t.Errorf("divider height %.3fpt, want near 21.006pt", top-bottom)
	}
	// Half the 0.6pt border + 2px border-spacing + 1px cell padding.
	if math.Abs(imageX-dividerX-2.1) > 0.01 {
		t.Errorf("SVG/divider horizontal gap %.3fpt, want 2.1pt", imageX-dividerX)
	}
	// The SVG's containing block is the positioned table, including its
	// 2px outer spacing above and below the one row.
	wantImageTop := top + 1.2 - (top-bottom+2.4)*0.32
	if math.Abs(imageY+18-wantImageTop) > 0.002 {
		t.Errorf("SVG top %.3f, want table-relative 32%% top %.3f", imageY+18, wantImageTop)
	}

	if gap := hashY - bottom; gap < 4.5 || gap > 6.5 {
		t.Errorf("hash baseline gap %.3fpt, want inside the cell near its 2mm bottom margin", gap)
	}
}
