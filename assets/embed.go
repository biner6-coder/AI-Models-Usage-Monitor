package assets

import _ "embed"

//go:embed app.ico
var AppICO []byte

//go:embed app-dark.ico
var AppDarkICO []byte

//go:embed app-light.ico
var AppLightICO []byte

//go:embed tray-light.ico
var TrayLightICO []byte

//go:embed tray-dark.ico
var TrayDarkICO []byte

//go:embed logo-128.png
var Logo128PNG []byte

//go:embed logo-dark-128.png
var LogoDark128PNG []byte
