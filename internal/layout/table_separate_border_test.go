package layout

import (
	"context"
	"fmt"
	"math"
	"testing"
)

func TestSeparateTableBorderStripsInsideBox(t *testing.T) {
	t.Parallel()

	for _, zoom := range []float64{0.8, 1, 1.25} {
		t.Run(fmt.Sprint(zoom), func(t *testing.T) {
			e := &engine{ctx: context.Background(), scale: zoom}
			style := ResolvedStyle{
				BorderTop:    border{Width: 3, PaintWidth: 2.25, Style: "solid"},
				BorderRight:  border{Width: 1, PaintWidth: 0.75, Style: "solid"},
				BorderBottom: border{Width: 4, PaintWidth: 3, Style: "solid"},
				BorderLeft:   border{Width: 2, PaintWidth: 1.5, Style: "solid"},
			}
			e.emitBorders(style, 10, 20, 100, 40)
			if len(e.ops) != 4 {
				t.Fatalf("got %d border operations, want four", len(e.ops))
			}
			for i, op := range e.ops {
				x, y, w, h, width := op.PaintLineGeometry()
				var edge, want float64
				switch i {
				case 0:
					edge, want = y-width/2, 20
				case 1:
					edge, want = x+width/2, 110
				case 2:
					edge, want = y+width/2, 60
				case 3:
					edge, want = x-width/2, 10
				}
				if math.Abs(edge-want) > 1e-9 {
					t.Errorf("side %d outer edge %.3f, want %.3f", i, edge, want)
				}
				if i%2 == 1 && (y != 20 || h != 40 || w != 0) {
					t.Errorf("vertical side shortened: y=%.3f h=%.3f w=%.3f", y, h, w)
				}
			}
		})
	}
}
