// Package statutorydesk exposes the certificate gate pointer for Determination Data - Statutory Desk.
package statutorydesk

const (
	SKU       = "DD-LINTER-149"
	GateBase  = "https://determinationdata.com/statutory-desk/"
	DefaultSrc = "pkg_go_dev"
)

// GateURL builds the tracked certificate gate URL.
func GateURL(src string) string {
	if src == "" {
		src = DefaultSrc
	}
	return GateBase + "?sku=" + SKU + "&gate=certificate&src=" + src
}
