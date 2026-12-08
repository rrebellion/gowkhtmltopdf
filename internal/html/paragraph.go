package html

// startsParagraphClosingBlock follows the paragraph-closing start tags in
// HTML's "in body" rules. CSS display values do not change these parsing rules.
// Table handling uses the standards-mode rule; this parser has no quirks mode.
func startsParagraphClosingBlock(name string) bool {
	switch name {
	case "address", "article", "aside", "blockquote", "center", "details",
		"dialog", "dir", "div", "dl", "fieldset", "figcaption", "figure",
		"footer", "header", "hgroup", "main", "menu", "nav", "ol", "p",
		"search", "section", "summary", "ul",
		"h1", "h2", "h3", "h4", "h5", "h6",
		"pre", "listing", "form", "li", "dd", "dt", "plaintext", "hr",
		"table", "xmp":
		return true
	default:
		return false
	}
}

// closeParagraphInButtonScope closes a paragraph and its open descendants.
// Scope boundaries keep an inner block from closing a paragraph outside a
// button, table cell, embedded object, or foreign-content subtree.
func (b *treeBuilder) closeParagraphInButtonScope() bool {
	for i := len(b.stack) - 1; i > 0; i-- {
		switch b.stack[i].Name {
		case "p":
			b.stack = b.stack[:i]

			return true
		case "applet", "caption", "html", "table", "td", "th", "marquee",
			"object", "template", "button", "svg", "math":
			return false
		}
	}

	return false
}
