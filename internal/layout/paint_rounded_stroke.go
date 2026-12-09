package layout

import (
	"math"

	"github.com/rrebellion/gowkhtmltopdf/internal/pdf"
)

type roundedStrokePoint struct{ x, y float64 }

type roundedStrokeCorner struct {
	from, control1, control2, to roundedStrokePoint
}

func makeRoundedStrokeCorner(from, vertex, end roundedStrokePoint) roundedStrokeCorner {
	const kappa = 0.5522847498

	return roundedStrokeCorner{
		from: from, to: end,
		control1: roundedStrokePoint{
			x: from.x + kappa*(vertex.x-from.x), y: from.y + kappa*(vertex.y-from.y),
		},
		control2: roundedStrokePoint{
			x: end.x + kappa*(vertex.x-end.x), y: end.y + kappa*(vertex.y-end.y),
		},
	}
}

func (corner roundedStrokeCorner) appendTo(content *pdf.Content) {
	if corner.from == corner.to {
		return
	}

	if corner.from.x == corner.to.x || corner.from.y == corner.to.y {
		content.LineTo(corner.to.x, corner.to.y)

		return
	}

	content.CurveTo(
		corner.control1.x, corner.control1.y,
		corner.control2.x, corner.control2.y,
		corner.to.x, corner.to.y,
	)
}

// maskedStrokeCorners uses one inset centerline for every side. The array is
// clockwise: top-right, bottom-right, bottom-left, top-left. Each entry connects
// the end of one straight side to the beginning of the next.
//
//nolint:varnamelen // PDF coordinates use conventional x/y names
func maskedStrokeCorners(op *Op, x, y, width float64) [4]roundedStrokeCorner {
	const half = 2.0
	inset := width / half
	left, right := x+inset, x+math.Max(inset, op.W-inset)
	bottom, top := y+inset, y+math.Max(inset, op.H-inset)
	rx, ry := OpRadiiXY(op)

	for i := range rx {
		rx[i] = math.Max(0, rx[i]-inset)
		ry[i] = math.Max(0, ry[i]-inset)

		if rx[i] == 0 || ry[i] == 0 {
			rx[i], ry[i] = 0, 0
		}
	}

	scaleRadiiXY(rx[:], ry[:], right-left, top-bottom)

	return [4]roundedStrokeCorner{
		makeRoundedStrokeCorner(
			roundedStrokePoint{right - rx[1], top}, roundedStrokePoint{right, top},
			roundedStrokePoint{right, top - ry[1]},
		),
		makeRoundedStrokeCorner(
			roundedStrokePoint{right, bottom + ry[2]}, roundedStrokePoint{right, bottom},
			roundedStrokePoint{right - rx[2], bottom},
		),
		makeRoundedStrokeCorner(
			roundedStrokePoint{left + rx[3], bottom}, roundedStrokePoint{left, bottom},
			roundedStrokePoint{left, bottom + ry[3]},
		),
		makeRoundedStrokeCorner(
			roundedStrokePoint{left, top - ry[0]}, roundedStrokePoint{left, top},
			roundedStrokePoint{left + rx[0], top},
		),
	}
}

// drawJoinedMaskedStroke emits each connected run as one path. Drawing every
// selected side separately would stroke a shared corner twice at different
// offsets, producing forked corners on multi-page rounded frames.
//
//nolint:varnamelen // PDF coordinates use conventional x/y names
func drawJoinedMaskedStroke(content *pdf.Content, op *Op, x, y, width float64) {
	sides := [4]uint8{StrokeMaskTop, StrokeMaskRight, StrokeMaskBottom, StrokeMaskLeft}
	corners := maskedStrokeCorners(op, x, y, width)
	first := 0
	closed := op.StrokeMask == StrokeMaskTop|StrokeMaskRight|StrokeMaskBottom|StrokeMaskLeft

	for i, side := range sides {
		previous := (i + len(sides) - 1) % len(sides)
		if op.StrokeMask&side != 0 && op.StrokeMask&sides[previous] == 0 {
			first = i

			break
		}
	}
	drawing := closed

	if closed {
		start := corners[len(corners)-1].to
		content.MoveTo(start.x, start.y)
	}

	for offset := range sides {
		i := (first + offset) % len(sides)
		if op.StrokeMask&sides[i] == 0 {
			continue
		}

		if !drawing {
			before := corners[(i+len(corners)-1)%len(corners)]
			content.MoveTo(before.from.x, before.from.y)
			before.appendTo(content)
			drawing = true
		}

		content.LineTo(corners[i].from.x, corners[i].from.y)
		corners[i].appendTo(content)

		if op.StrokeMask&sides[(i+1)%len(sides)] == 0 {
			content.Stroke()
			drawing = false
		}
	}

	if drawing {
		content.Stroke()
	}
}
