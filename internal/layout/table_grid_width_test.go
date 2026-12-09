package layout

import "testing"

func TestHintedColumnsFitUsedTableWidth(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		name          string
		preferred     []float64
		minimum       []float64
		absolute      []float64
		percent       []float64
		width, chrome float64
		wantWidth     float64
	}{
		{
			"absolute-hints", []float64{90, 160, 160, 110}, []float64{60, 30, 30, 40},
			[]float64{100, 170, 170, 110}, []float64{-1, -1, -1, -1}, 480, 10, 480,
		},
		{"percent-hints", []float64{80, 80}, []float64{20, 20}, []float64{-1, -1}, []float64{80, 80}, 100, 0, 100},
		{
			"mixed-auto", []float64{100, 100, 80}, []float64{30, 30, 20},
			[]float64{120, 120, -1}, []float64{-1, -1, -1}, 200, 0, 200,
		},
		{"minimum-overflow", []float64{120, 120}, []float64{80, 90}, []float64{120, 120}, []float64{-1, -1}, 100, 0, 170},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			columns, width := sizeTableColumns(tableColumnEnv{
				colW: testCase.preferred, colMin: testCase.minimum, colAbs: testCase.absolute,
				colPct: testCase.percent, tableW: testCase.width, availW: 600, chrome: testCase.chrome,
			})
			if !near(width, testCase.wantWidth) {
				t.Fatalf("table width=%g, want %g", width, testCase.wantWidth)
			}
			sum := testCase.chrome

			for i, col := range columns {
				sum += col

				if col < testCase.minimum[i]-0.01 {
					t.Fatalf("column %d width=%g below content minimum %g", i, col, testCase.minimum[i])
				}
			}

			if !near(sum, width) {
				t.Fatalf("grid=%g, table border box=%g", sum, width)
			}
		})
	}
}

func TestInlineBlockFrameContainsOversubscribedTableHints(t *testing.T) {
	t.Parallel()

	source := `<html><body><div class="frame"><table>` + "\n" +
		`<tr><td>First</td><td>Second</td><td>Third</td><td>Fourth</td></tr>` + "\n" +
		`<tr><td>Checksum</td><td colspan="3" class="long">` +
		`0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef</td></tr>` + "\n" +
		`</table></div></body></html>`
	res := layoutHTML(t, source, sheet(t, `
body{margin:0;font-size:8pt}
.frame{display:inline-block;border:2px solid;padding:10px 0}
table{width:400pt;border-spacing:0}
td{width:140pt;padding:0}
.long{width:35rem;word-break:break-all}`))
	frame := findBoxByClass(t, res, "frame")
	table := findBox(t, res, "table")
	left, width := (&engine{scale: 1}).contentBox(frame.x, frame.w, frame.style)

	if table.x < left-0.01 || table.x+table.w > left+width+0.01 {
		t.Fatalf("table [%g,%g] escapes frame content [%g,%g]", table.x, table.x+table.w, left, left+width)
	}

	for _, op := range res.Ops {
		if op.Kind == OpText && op.X+op.W > left+width+0.01 {
			t.Fatalf("text escapes frame: %+v", op)
		}
	}
}

func TestNestedInlineBlockFramesUseNestedTableIntrinsicWidth(t *testing.T) {
	t.Parallel()

	const src = `<html><body><div class="outer"><div class="inner"><svg width="140" height="43"></svg><table>` + "\n" +
		`<tbody><tr><th></th><th>Лицо, подписавшее документ</th>` +
		`<th>Тип подписи</th><th>Дата и время подписания</th></tr>` + "\n" +
		`<tr><td>Подписант</td><td>ООО «Тестовый PDF» (ИНН: 000000000000)</td><td>` +
		`Подписано неквалифицированной простой подписью ООО "Тесты Тест" по доверенности ` +
		`ООО «Тестовый PDF»</td><td>01.01.2000 00:00:00 GMT +0300</td></tr>` + "\n" +
		`<tr><td>Подписант</td><td>ООО "Тесты Тест" (ИНН: 0000000000)</td><td>` +
		`Подписано неквалифицированной простой подписью</td><td>01.01.2000 00:00:00 GMT +0300</td></tr>` + "\n" +
		`<tr><td>Контрольная сумма документа</td><td colspan="3" class="checksum">` +
		`0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef</td></tr>` + "\n" +
		`</tbody>` + "\n" +
		`</table></div></div></body></html>`
	styles := sheet(t, `
body{margin:0}
.outer,.inner{display:inline-block;position:relative}
.inner{font-size:.75rem;border:2px solid;padding:1rem 0;margin:1rem;max-width:80rem}
tr{display:flex;margin:.5rem;padding-left:1rem;padding-bottom:.75rem;border-bottom:1px solid}
th,td{display:flex;width:14rem;margin:.25rem 1rem 0 .5rem;padding-bottom:.5rem}
.checksum{width:35rem}`)

	res := layoutHTML(t, src, styles)
	inner := findBoxByClass(t, res, "inner")
	table := findBox(t, res, "table")

	if table.w < 400 {
		t.Fatalf("nested table width %.2f is unexpectedly narrow; want at least 400pt", table.w)
	}

	if inner.w < table.w-0.01 {
		t.Fatalf("inner inline-block width %.2f is narrower than nested table %.2f", inner.w, table.w)
	}
}
