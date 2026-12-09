package convert

import (
	"math"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

//nolint:cyclop,funlen // The single PDF regression compares all related footer positions.
func TestSigningInlineFooterPDFKeepsTextPositions(t *testing.T) {
	t.Parallel()

	const hash = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	html := regexp.MustCompile(`(?s)<span>.*?</span>`).ReplaceAllString(signingFooterHTML(), "<span>"+hash+"</span>")
	html = strings.ReplaceAll(html, "01.01.2000 00:00:00", "03.01.2000 00:00:00")
	html = strings.ReplaceAll(html, "right:90px", "right:-85px")
	html = strings.ReplaceAll(html, `viewBox="180 0 225 140"`, `viewBox="105 -25 100 70"`)
	html = strings.ReplaceAll(html, "position:absolute;top:32%", "margin-top:auto;margin-bottom:auto")
	req, _ := newCommand(t, html, "")
	data := runPDF(t, req)

	// This variant uses an ordinary inline SVG and negative right
	// offset. The path artwork does not change the replaced-element geometry.
	// Keep the date/hash baselines fixed while checking decoration alignment.
	var line, image, hashText, date []string
	hashRE := regexp.MustCompile(`(?m)([-\d.]+) ([-\d.]+) Td\n0 Tc\n\(` + hash + `\) Tj`)
	dateRE := regexp.MustCompile(`(?m)([-\d.]+) ([-\d.]+) Td\n0 Tc\n\(03\.01\.2000`)
	imageRE := regexp.MustCompile(`(?m)84 0 0 18 ([-\d.]+) ([-\d.]+) cm`)

	streams := pdfContentStreams(data)
	for _, stream := range streams {
		if m := footerLineRE.FindStringSubmatch(stream); len(m) > 0 {
			line = m
		}

		if m := imageRE.FindStringSubmatch(stream); len(m) > 0 {
			image = m
		}

		if m := hashRE.FindStringSubmatch(stream); len(m) > 0 {
			hashText = m
		}

		if m := dateRE.FindStringSubmatch(stream); len(m) > 0 {
			date = m
		}
	}

	if line == nil || image == nil || hashText == nil || date == nil {
		t.Fatal("footer operations missing")
	}

	number := func(s string) float64 {
		t.Helper()
		value, err := strconv.ParseFloat(s, 64)

		if err != nil {
			t.Fatal(err)
		}

		return value
	}
	hashY, dateY := number(hashText[2]), number(date[2])
	dividerX := number(line[1])
	dividerBottom, dividerTop := min(number(line[2]), number(line[4])), max(number(line[2]), number(line[4]))
	imageX, imageBottom := number(image[1]), number(image[2])
	t.Logf("hash y=%.3f date y=%.3f; divider x=%.3f y=[%.3f,%.3f]; SVG x=%.3f bottom=%.3f",
		hashY, dateY, dividerX, dividerBottom, dividerTop, imageX, imageBottom)

	if math.Abs(hashY-22.124) > 0.002 || math.Abs(dateY-28.124) > 0.002 {
		t.Errorf("text moved: date %.3f hash %.3f; want existing 28.124 and 22.124pt baselines", dateY, hashY)
	}

	if math.Abs(dividerX-529.35) > 0.002 || math.Abs(imageX-531.45) > 0.002 {
		t.Errorf("horizontal positions changed: divider %.3f SVG %.3f", dividerX, imageX)
	}

	if gap := hashY - dividerBottom; math.Abs(gap-6.00167) > 0.15 {
		t.Errorf("divider bottom gap %.3fpt, want Wicked-relative gap near 6pt", gap)
	}

	if gap := hashY - imageBottom; math.Abs(gap-3.601) > 0.25 {
		t.Errorf("SVG viewport bottom gap %.3fpt, want Wicked-relative gap near 3.6pt", gap)
	}

	if math.Abs(dividerTop-dividerBottom-21.070866) > 0.002 {
		t.Errorf("divider height changed to %.3fpt", dividerTop-dividerBottom)
	}
}
