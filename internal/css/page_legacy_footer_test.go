package css

import "testing"

func TestParseLegacyPageFooterUsesPagePositioning(t *testing.T) {
	t.Parallel()

	str := mustSheet(t, `@media print {
		@page {
			size: A4;
			footer {
				position: absolute;
				bottom: 0;
				width: 100%;
				height: 140px;
				margin-top: -140px;
			}
		}
	}`)
	if len(str.Rules) != 1 {
		t.Fatalf("Rules = %+v, want one footer rule", str.Rules)
	}

	rule := str.Rules[0]
	if rule.Media != "print" || len(rule.Selectors) != 1 || rule.Selectors[0].Parts[0].Tag != "footer" {
		t.Fatalf("footer rule = %+v, want footer selector in print media", rule)
	}

	want := map[string]string{
		"position":   "absolute",
		"bottom":     "0",
		"width":      "100%",
		"height":     "140px",
		"margin-top": "-140px",
		"top":        "100%",
	}
	for _, decl := range rule.Decls {
		if value, ok := want[decl.Prop]; ok {
			if decl.Value != value {
				t.Errorf("%s = %q, want %q", decl.Prop, decl.Value, value)
			}

			delete(want, decl.Prop)
		}
	}

	if len(want) != 0 {
		t.Errorf("missing footer declarations: %v; got %+v", want, rule.Decls)
	}
}
