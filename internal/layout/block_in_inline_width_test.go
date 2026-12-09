package layout

import "testing"

func TestBlockInInlineUsesContainingWidth(t *testing.T) {
	t.Parallel()

	for _, width := range []string{"auto", "50%"} {
		t.Run(width, func(t *testing.T) {
			t.Parallel()

			cssText := `
td { text-align:center; padding:0 }
p { margin:0; width:` + width + `; background-image:
repeating-linear-gradient(180deg, transparent, transparent 19px, #000 20px) }
`
			res := layoutHTML(t, `<table style="width:300pt"><tr><td>
signature<br><i><p>signature caption</p></i>
</td></tr></table>`, sheet(t, cssText))
			var backgrounds int

			for _, op := range res.Ops {
				if op.Kind == OpImage {
					backgrounds++

					if op.W <= 0 || op.W > 300.1 || op.X < 0 || op.X+op.W > testViewport {
						t.Errorf("background outside containing block: x=%g w=%g", op.X, op.W)
					}
				}
			}

			if backgrounds == 0 {
				t.Fatal("paragraph gradient missing; CSS must be passed through Options.Sheets")
			}

			if res.MaxContentX > testViewport+0.1 {
				t.Errorf("content width=%g, want viewport %g", res.MaxContentX, testViewport)
			}
		})
	}
}
