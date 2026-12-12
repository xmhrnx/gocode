package remoteui

import (
	"github.com/xmhrnx/giode/v2"

	"gocode/ui/theme"
)

// outlineButton is a bordered button.
func outlineButton(label string, onClick func()) *giode.ButtonElement {
	return giode.Button(label, giode.Styles{BorderColor: theme.Border, Color: theme.Text, BorderRadius: 10,
		Padding: giode.SymmetricInset(18, 12)}).Variant(giode.VariantOutlined).OnClick(onClick)
}
