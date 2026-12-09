package convert

import (
	"bytes"
	"compress/zlib"
	"io"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

var footerLineRE = regexp.MustCompile(`(?m)([-\d.]+) ([-\d.]+) m\n([-\d.]+) ([-\d.]+) l\nS`)

//nolint:cyclop // One regression check reads line geometry and text from a single PDF pass.
func TestSigningFooterPDFAlignment(t *testing.T) {
	t.Parallel()

	req, _ := newCommand(t, signingFooterHTML(), "")
	pdfBytes := runPDF(t, req)

	textRE := regexp.MustCompile(`(?m)([-\d.]+) ([-\d.]+) Td\n0 Tc\n\(TESTTOKEN[^)]*\) Tj`)
	var foundLine, foundText bool

	var dividerX, dividerBottom, dividerTop, tokenBaseline float64
	streams := pdfContentStreams(pdfBytes)

	for _, match := range streams {
		if m := footerLineRE.FindStringSubmatch(match); len(m) == 5 {
			lineX1, _ := strconv.ParseFloat(m[1], 64)
			y1, _ := strconv.ParseFloat(m[2], 64)
			lineX2, _ := strconv.ParseFloat(m[3], 64)
			y2, _ := strconv.ParseFloat(m[4], 64)

			if lineX1 == lineX2 && y1 != y2 {
				dividerX, dividerBottom, dividerTop, foundLine = lineX1, min(y1, y2), max(y1, y2), true
			}
		}

		if m := textRE.FindStringSubmatch(match); len(m) == 3 {
			tokenBaseline, _ = strconv.ParseFloat(m[2], 64)
			foundText = true
		}
	}

	if !foundLine || !foundText {
		t.Fatalf("footer operators not found: divider=%v text=%v", foundLine, foundText)
	}

	baselineGap := tokenBaseline - dividerBottom
	t.Logf("PDF divider x=%.2fpt y=[%.2f, %.2f], token baseline=%.2f gap=%.2fpt",
		dividerX, dividerBottom, dividerTop, tokenBaseline, baselineGap)

	if dividerBottom < 0 || dividerTop > 841.89 || tokenBaseline < 0 || tokenBaseline > 841.89 {
		t.Fatalf("fixed footer is outside the A4 page: divider y=[%.2f, %.2f], token baseline=%.2f",
			dividerBottom, dividerTop, tokenBaseline)
	}

	if delta := dividerX - 508.03; delta < -2 || delta > 2 {
		t.Errorf("divider X = %.2fpt, want reference near 508.03pt", dividerX)
	}

	if delta := baselineGap - 5.4; delta < -1.2 || delta > 1.2 {
		t.Errorf("token baseline gap = %.2fpt, want reference near 5.4pt", baselineGap)
	}

	if dividerHeight := dividerTop - dividerBottom; dividerHeight < 19.2 || dividerHeight > 21.6 {
		t.Errorf("divider height = %.2fpt, want reference near 20.4pt", dividerHeight)
	}
}

//nolint:lll // HTML is embedded as a raw string so the test uses the exact fixture markup.
func signingFooterHTML() string {
	return `<html><head><style>
body{width:210mm;height:297mm;margin:0}
td{padding-bottom:.5rem}
tr{border-bottom:1px solid #2f67bb}
.stamp-content{font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,Oxygen,Ubuntu,Cantarell,'Open Sans','Helvetica Neue',sans-serif,sans-serif;font-weight:300;font-size:.75rem;box-sizing:border-box;margin:auto;display:inline-block;border:none;padding:0}
.credentials{display:inline-block;margin:2mm;color:#2f67bb;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,Oxygen,Ubuntu,Cantarell,'Open Sans','Helvetica Neue',sans-serif,sans-serif;font-weight:300;font-size:.6rem}
</style></head><body>
<table style="position:fixed;bottom:-195px;right:90px">
<td style="text-align:right;border-right:1px solid #2f67bb;padding-bottom:0;padding-top:0">
<div class="credentials">
      <div>01.01.2000 00:00:00 +0300 (MSK)</div>
      <span>TESTTOKEN0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789TESTTOKEN0123456789ABCD</span>
    </div>
</td><td style="padding-bottom:0"><div class="stamp-content">
<svg width="140" height="30" viewBox="180 0 225 140" fill="none" xmlns="http://www.w3.org/2000/svg" style="position:absolute;top:32%">
<path d="M387.518 31.0701L400.81 17.959H392.411L380.33 30.2278V17.959H373.541V45.7387H380.33V32.4845L392.459 45.7387H400.937L387.518 31.0701Z" fill="#2f67bb"/>
<path d="M124.392 10.1553H106.988V45.7381H114.224V34.2162H123.978C131.962 34.2479 137.301 29.4008 137.253 22.0904C137.253 14.923 132.122 10.1553 124.392 10.1553ZM122.846 28.4632H114.24V15.9083H122.846C127.293 15.9083 129.89 18.1968 129.89 22.0904C129.89 26.1111 127.293 28.4632 122.846 28.4632Z" fill="#2f67bb"/>
<path d="M154.53 17.4512C145.557 17.4512 139.915 23.0135 139.915 31.8814C139.915 40.7174 145.557 46.248 154.53 46.248C163.534 46.248 169.176 40.7174 169.176 31.8814C169.176 23.0135 163.534 17.4512 154.53 17.4512ZM154.53 40.8605C149.557 40.8605 146.688 37.1576 146.688 31.9608C146.688 26.4303 149.605 22.8863 154.53 22.8863C159.646 22.8863 162.466 26.3191 162.466 31.643C162.466 37.4278 159.789 40.8605 154.53 40.8605Z" fill="#2f67bb"/>
<path d="M295.049 27.3666C298.555 26.0158 300.882 23.1075 300.882 19.2774C300.882 13.8105 296.754 10.1553 289.614 10.1553H271.271V45.7381H277.885H278.347H290.124C297.822 45.7381 302.205 41.9875 302.205 35.9961C302.221 31.5939 299.448 28.6062 295.049 27.3666ZM278.363 15.6699H288.403C291.878 15.6699 293.854 17.4021 293.854 20.3422C293.854 23.2823 291.846 25.0145 288.355 25.0145H278.363V15.6699ZM289.041 40.2552H278.347V30.5609H289.041C292.69 30.5609 294.826 32.3727 294.826 35.424C294.842 38.4594 292.69 40.2552 289.041 40.2552Z" fill="#2f67bb"/>
<path d="M320.581 17.4512C311.609 17.4512 305.967 23.0135 305.967 31.8814C305.967 40.7174 311.609 46.248 320.581 46.248C329.586 46.248 335.228 40.7174 335.228 31.8814C335.228 23.0135 329.586 17.4512 320.581 17.4512ZM320.581 40.8605C315.609 40.8605 312.74 37.1576 312.74 31.9608C312.74 26.4303 315.657 22.8863 320.581 22.8863C325.697 22.8863 328.518 26.3191 328.518 31.643C328.518 37.4278 325.841 40.8605 320.581 40.8605Z" fill="#2f67bb"/>
<path d="M200.827 17.959H192.428L180.348 30.2278V17.959H173.574V45.7387H180.348V32.4845L192.476 45.7387H200.955L187.551 31.0701L200.827 17.959Z" fill="#2f67bb"/>
<path d="M215.712 17.4648C206.979 17.4648 201.146 23.1225 201.146 31.609C201.146 40.6358 206.979 46.3093 216.302 46.3093C222.725 46.3093 227.713 43.6871 229.817 37.0282L223.012 36.9964C221.848 39.6663 219.713 40.9854 216.19 40.9854C211.553 40.9854 208.206 38.1407 208.015 33.6908H230.072C230.662 23.5993 225.562 17.4648 215.712 17.4648ZM208.126 28.9232C208.317 25.5381 211.6 22.6139 215.728 22.6139C220.701 22.6139 223.203 25.7606 223.442 28.9232C223.41 28.9073 208.126 28.9232 208.126 28.9232Z" fill="#2f67bb"/>
<path d="M231.698 23.4418H241.42V45.7387H248.13V23.4418H257.915V17.959H231.698V23.4418Z" fill="#2f67bb"/>
<path d="M355.818 17.4512C351.786 17.4512 348.551 18.802 346.113 21.3925L346.065 17.9597H339.674V55.9263H346.447C346.447 55.9263 346.447 42.5292 346.447 42.5768C348.647 44.9289 351.946 46.2639 355.802 46.2639C363.691 46.2639 368.951 40.781 368.951 32.0244C368.967 23.0611 363.707 17.4512 355.818 17.4512ZM354.129 40.7651C349.236 40.7651 346.336 37.4754 346.336 31.8814C346.336 26.2714 349.236 22.9817 354.129 22.9817C359.07 22.9817 362.002 26.3508 362.002 32.0721C361.986 37.539 359.07 40.7651 354.129 40.7651Z" fill="#2f67bb"/>
<path d="M0 0V7.00849L41.9473 10.9498L78.9221 14.0964C79.1452 14.1123 79.1452 14.4461 78.9221 14.462L41.9473 17.6722L0 21.6929V34.1843L41.9473 38.205L78.9221 41.4152C79.1452 41.4311 79.1452 41.7649 78.9221 41.7808L41.9473 44.9274L0 48.8687V55.8772L83.8946 47.8516V35.3285L41.9473 31.3237L4.78123 28.0975C4.5581 28.0816 4.5581 27.7479 4.78123 27.732L41.9473 24.5059L83.8946 20.501V7.97792L0 0Z" fill="#2f67bb"/>
</svg>
</div></td></table></body></html>`
}

func pdfContentStreams(data []byte) []string {
	var streams []string
	streamRE := regexp.MustCompile(`(?s)(<<.*?>>)\s*stream\r?\n(.*?)\r?\nendstream`)
	matches := streamRE.FindAllSubmatch(data, -1)

	for _, match := range matches {
		if !bytes.Contains(match[1], []byte("FlateDecode")) {
			continue
		}
		reader, err := zlib.NewReader(bytes.NewReader(match[2]))

		if err != nil {
			continue
		}

		content, err := io.ReadAll(reader)
		_ = reader.Close()

		if err == nil && strings.Contains(string(content), "BT") {
			streams = append(streams, string(content))
		}
	}

	return streams
}
