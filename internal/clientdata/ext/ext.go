// Package clientext holds the compiled code that BB MCG adds to the two game clients: the "Bảo vệ" button of the bag and the Thú Vương and Đào Kim panels.
// The sources lie next to it; scripts/patch_client_ext -build compiles them.
package clientext

import _ "embed"

var (
	//go:embed mcgext.abc
	Flash []byte
	//go:embed mcg-ext.js
	H5 []byte
)
