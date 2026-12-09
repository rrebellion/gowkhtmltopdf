package layout

import (
	"strings"
	"testing"
)

func TestFooterBlankCellDoesNotHideFollowingText(t *testing.T) {
	t.Parallel()

	src := `<html><body><footer style="overflow:hidden"><table><tr>
<td><p>Platform description</p><p>OGRN: 0000000000000</p><p>INN: 0000000000</p></td>
<td><p>Address</p><p>Address continuation</p></td><td></td>
<td><p>Phone</p><p>Email</p><p>Website</p></td>
</tr></table></footer></body></html>`
	res := layoutHTML(t, src, sheet(t, `body{margin:0;font-size:10pt} p{margin:10pt 0}`))

	for _, want := range []string{"Platform description", "OGRN: 0000000000000", "INN: 0000000000", "Email", "Website"} {
		found := false

		for _, op := range res.Ops {
			if op.Kind == OpText && strings.Contains(op.Text, want) {
				found = true

				break
			}
		}

		if !found {
			t.Errorf("missing text %q after footer table layout", want)
		}
	}
}
