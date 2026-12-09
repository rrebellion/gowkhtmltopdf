package layout

import "testing"

func TestLegacyPageFooterNegativeMarginOffsetsToBodyEnd(t *testing.T) {
	t.Parallel()

	cssSheet := sheet(t, `
@media print {
  body { position: relative; min-height: 200pt; }
  @page {
    size: A4;
    footer {
      position: absolute;
      bottom: 0;
      width: 100%;
      height: 40pt;
      margin-top: -40pt;
    }
  }
}
body { margin: 0; }
`)
	res := layoutHTMLAtViewport(t, `<html><body>
<main>Signature</main>
<footer style="bottom:0">Footer</footer>
</body></html>`, 400, 400, cssSheet)

	footer := findBoxByTag(res.root, "footer")
	if footer == nil {
		t.Fatal("footer box missing")
	}
	body := findBoxByTag(res.root, "body")

	if body == nil {
		t.Fatal("body box missing")
	}

	if !near(footer.y, body.y+body.height) {
		t.Fatalf("footer top = %.2f, body bottom = %.2f", footer.y, body.y+body.height)
	}
}

func findBoxByTag(root *box, tag string) *box {
	if root == nil {
		return nil
	}

	if root.node != nil && root.node.Name == tag {
		return root
	}

	for _, child := range root.children {
		if found := findBoxByTag(child, tag); found != nil {
			return found
		}
	}

	return nil
}
