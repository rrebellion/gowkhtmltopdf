package layout

import (
	"strings"
	"testing"

	"github.com/rrebellion/gowkhtmltopdf/internal/css"
)

func TestTableDefaultVerticalAlign(t *testing.T) {
	t.Parallel()

	for _, group := range []string{"", "thead", "tbody", "tfoot"} {
		name := group
		if name == "" {
			name = "direct-row"
		}

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			source := `<tr><th>Label</th><td>Value</td></tr>`
			if group != "" {
				source = "<" + group + ">" + source + "</" + group + ">"
			}
			root := mustParse(t, "<html><body><table>"+source+"</table></body></html>")

			for _, override := range []string{"", "top", "baseline", "bottom"} {
				var sheets []*css.Stylesheet
				want := cssVerticalAlignMiddle

				if override != "" {
					sheets = append(sheets, sheet(t, "tr { vertical-align: "+override+" }"))
					want = override
				}
				styles := resolveStyles(root, sheets, "print", testViewport, 800)

				for _, tag := range []string{"tr", "th", "td"} {
					node := findElementByName(root, tag)
					if node == nil {
						t.Fatalf("missing %s", tag)
					}

					if got := styles[node].VerticalAlign; got != want {
						t.Errorf("%s with row override %q: vertical-align = %q, want %q", tag, override, got, want)
					}
				}
			}
		})
	}
}

//nolint:cyclop // One fixture checks ordered text and explicit baseline style together.
func TestTableRowspanSVGDoesNotLowerFirstRowText(t *testing.T) {
	t.Parallel()

	res := layoutHTML(t, `<html><body><table>
	<tr><td>PAYEE</td><td>COMPANY</td><td rowspan="5">
	<svg xmlns="http://www.w3.org/2000/svg" width="120" height="120" viewBox="0 0 120 120">
	<path d="M0 0H120V120H0Z"/></svg></td></tr>
	<tr><td>INN</td><td>123</td></tr>
	<tr><td>BIK</td><td>456</td></tr>
	<tr><td>ACCOUNT</td><td>789</td></tr>
	<tr><td>CORR</td><td>012</td></tr>
	<tr><td style="vertical-align:baseline">PURPOSE</td><td>RETURN</td></tr>
	</table></body></html>`, sheet(t, `
	body { margin:0; font-size:11px }
	table { width:500pt }
	tr { line-height:20px }
	td { padding:10px 0 }
	`))

	texts := make(map[string]Op)
	for _, op := range opsOfKind(res, OpText) {
		texts[strings.TrimSpace(op.Text)] = op
	}
	labels := []string{"PAYEE", "INN", "BIK", "ACCOUNT", "CORR", "PURPOSE"}

	for labelIndex, label := range labels {
		current, ok := texts[label]
		if !ok {
			t.Fatalf("missing %s text", label)
		}

		if labelIndex > 0 && current.Y <= texts[labels[labelIndex-1]].Y {
			t.Errorf("%s at y=%.2f must follow %s at y=%.2f",
				label, current.Y, labels[labelIndex-1], texts[labels[labelIndex-1]].Y)
		}
	}
	company, ok := texts["COMPANY"]

	if !ok {
		t.Fatal("missing COMPANY text")
	}

	if !near(texts["PAYEE"].Y, company.Y) {
		t.Errorf("first row label/value differ: %.2f and %.2f", texts["PAYEE"].Y, company.Y)
	}

	for _, b := range res.boxes {
		if b.node != nil && b.node.Name == "td" && b.node.Attribute("style") == "vertical-align:baseline" {
			if b.style.VerticalAlign != "baseline" {
				t.Errorf("explicit cell baseline replaced by %q", b.style.VerticalAlign)
			}

			return
		}
	}

	t.Fatal("missing explicit baseline cell")
}
