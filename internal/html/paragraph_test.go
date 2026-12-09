package html

import (
	"strings"
	"testing"
)

func TestParagraphClosesBeforeBlock(t *testing.T) {
	t.Parallel()

	for _, tag := range []string{
		"address", "article", "aside", "blockquote", "center", "details",
		"dialog", "dir", "div", "dl", "fieldset", "figcaption", "figure",
		"footer", "header", "hgroup", "main", "menu", "nav", "ol", "p",
		"search", "section", "summary", "ul", "h1", "h2", "h3", "h4",
		"h5", "h6", "pre", "listing", "form", "li", "dd", "dt", "table",
	} {
		t.Run(tag, func(t *testing.T) {
			t.Parallel()

			root := mustParse(t, `<div id="outer"><p><span>before<`+tag+`>after</`+tag+`></div>`)
			outer := root.FirstChild("div")
			assertChildren(t, outer, "p", tag)

			if got := outer.FirstChild("p").TextContent(); got != "before" {
				t.Fatalf("paragraph text = %q, want before", got)
			}
			block := outer.Children[1]

			if block.Parent != outer || block.TextContent() != "after" {
				t.Fatalf("block has wrong parent or text:\n%s", treeString(outer))
			}
		})
	}
}

//nolint:lll // The authored malformed HTML is the parser regression input.
func TestParagraphCommissionHeader(t *testing.T) {
	t.Parallel()

	root := mustParse(t, `<header><p style="font-weight:bold;text-decoration:underline"><div Countries.legal_status_full="" id="">"Тесты Тест" (ООО "ТЕСТЫ ТЕСТ")</div></p></header>`)
	header := root.FirstChild("header")
	assertChildren(t, header, "p", "div", "p")

	if header.Children[0].TextContent() != "" || header.Children[2].TextContent() != "" {
		t.Fatal("company text leaked into an empty paragraph")
	}

	if got := header.Children[1].TextContent(); got != `"Тесты Тест" (ООО "ТЕСТЫ ТЕСТ")` {
		t.Fatalf("company text = %q", got)
	}
}

func TestParagraphScopeBoundary(t *testing.T) {
	t.Parallel()

	for _, boundary := range []string{"button", "td", "th", "caption", "object", "template", "svg", "math"} {
		t.Run(boundary, func(t *testing.T) {
			t.Parallel()

			root := mustParse(t, `<p><`+boundary+`><div>inside</div></p>after</`+boundary+`>tail</p>`)
			para := root.FirstChild("p")
			bound := para.FirstChild(boundary)

			if bound == nil || bound.FirstChild("div") == nil || bound.Parent != para {
				t.Fatalf("block closed paragraph across %s:\n%s", boundary, treeString(root))
			}
			// A stray </p> inside the boundary creates an empty inner p;
			// it must not pop the outer paragraph.
			assertChildren(t, bound, "div", "p")

			if got := bound.TextContent(); got != "insideafter" {
				t.Fatalf("boundary text = %q, want insideafter", got)
			}
		})
	}
}

func TestParagraphKeepsInlineChildren(t *testing.T) {
	t.Parallel()

	root := mustParse(t, `<p>before<span>span</span><a href="/">link</a><br><img src="x"><input>after</p>`)
	para := root.FirstChild("p")
	assertChildren(t, para, "span", "a", "br", "img", "input")

	if len(root.Children) != 1 || para.TextContent() != "beforespanlinkafter" {
		t.Fatalf("inline children closed paragraph:\n%s", treeString(root))
	}
}

func TestParagraphStrayEndAtDepthLimit(t *testing.T) {
	t.Parallel()

	root := mustParse(t, strings.Repeat("<div>", maxElementDepth)+`</p>tail`)
	node := root

	for range maxElementDepth {
		node = node.FirstChild("div")
		if node == nil {
			t.Fatal("stray paragraph end popped an open div")
		}
	}

	if len(node.Children) != 1 || node.Children[0].Text != "tail" {
		t.Fatal("depth-limited paragraph recovery changed the current parent")
	}
}
