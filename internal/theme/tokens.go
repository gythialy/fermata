package theme

import "github.com/egoist/mygo/ui"

// The contract's token values, as strings. docs/design/generated_test.go
// compares these against docs/design/contract.json, so a value can only change
// in the contract; the views draw the ui.Color forms below.
//
// This is the whole token layer: no view file writes a hex literal, and the
// raw-value gate treats every other package as a consumer.
const (
	BackgroundLightHex = "#F6F4ED"
	BackgroundDarkHex  = "#121513"

	SurfaceLightHex = "#FBFAF5"
	SurfaceDarkHex  = "#1B211D"

	OnSurfaceLightHex = "#171A17"
	OnSurfaceDarkHex  = "#ECEDE5"

	OnSurfaceMutedLightHex = "#5D635B"
	OnSurfaceMutedDarkHex  = "#A8AEA4"

	OutlineLightHex = "#D6D4CA"
	OutlineDarkHex  = "#2E342F"

	AccentLightHex = "#B8432F"
	AccentDarkHex  = "#F0836C"

	OnAccentLightHex = "#FFFFFF"
	OnAccentDarkHex  = "#451009"

	DangerLightHex = "#B3261E"
	DangerDarkHex  = "#F2B8B5"

	WarningLightHex = "#8A5A00"
	WarningDarkHex  = "#F0C36A"

	SuccessLightHex = "#3E5F4E"
	SuccessDarkHex  = "#A9C8B4"

	// Sidebar sits one step under Surface: the settings source list must read
	// as a rail beside the page, not as another card.
	SidebarLightHex = "#F0EEE6"
	SidebarDarkHex  = "#171B18"

	// The banner is the one attention colour that is not danger; it carries
	// the "keep one" and update notices.
	BannerSurfaceLightHex = "#F7E8C8"
	BannerSurfaceDarkHex  = "#3A2E12"
	BannerOutlineLightHex = "#E6CF9F"
	BannerOutlineDarkHex  = "#5A4A22"
	OnBannerLightHex      = "#4A3600"
	OnBannerDarkHex       = "#F0C36A"

	// TileOutline draws the app icon's tile in About: softer than a control
	// outline, because a 72 pt tile does not need a hard edge.
	TileOutlineLightHex = "#DCDAD1"
	TileOutlineDarkHex  = "#2E342F"

	// The rhythm summary's chips: the mini one on the success wash, the long
	// one on the break field's pine. Both are washes, so they are written as
	// their own roles rather than as alpha over another token.
	ChipMiniLightHex = "#D7E3D9"
	ChipMiniDarkHex  = "#2B4A41"
	ChipLongLightHex = "#2B4A41"
	ChipLongDarkHex  = "#3E5F4E"
)

// The same tokens as colours, for the views.
var (
	BackgroundLight = ui.Hex(BackgroundLightHex)
	BackgroundDark  = ui.Hex(BackgroundDarkHex)

	SurfaceLight = ui.Hex(SurfaceLightHex)
	SurfaceDark  = ui.Hex(SurfaceDarkHex)

	OnSurfaceLight = ui.Hex(OnSurfaceLightHex)
	OnSurfaceDark  = ui.Hex(OnSurfaceDarkHex)

	OnSurfaceMutedLight = ui.Hex(OnSurfaceMutedLightHex)
	OnSurfaceMutedDark  = ui.Hex(OnSurfaceMutedDarkHex)

	OutlineLight = ui.Hex(OutlineLightHex)
	OutlineDark  = ui.Hex(OutlineDarkHex)

	OnAccentLight = ui.Hex(OnAccentLightHex)
	OnAccentDark  = ui.Hex(OnAccentDarkHex)

	DangerLight = ui.Hex(DangerLightHex)
	DangerDark  = ui.Hex(DangerDarkHex)

	WarningLight = ui.Hex(WarningLightHex)
	WarningDark  = ui.Hex(WarningDarkHex)

	SuccessLight = ui.Hex(SuccessLightHex)
	SuccessDark  = ui.Hex(SuccessDarkHex)

	SidebarLight = ui.Hex(SidebarLightHex)
	SidebarDark  = ui.Hex(SidebarDarkHex)

	BannerSurfaceLight = ui.Hex(BannerSurfaceLightHex)
	BannerSurfaceDark  = ui.Hex(BannerSurfaceDarkHex)
	BannerOutlineLight = ui.Hex(BannerOutlineLightHex)
	BannerOutlineDark  = ui.Hex(BannerOutlineDarkHex)
	OnBannerLight      = ui.Hex(OnBannerLightHex)
	OnBannerDark       = ui.Hex(OnBannerDarkHex)

	TileOutlineLight = ui.Hex(TileOutlineLightHex)
	TileOutlineDark  = ui.Hex(TileOutlineDarkHex)

	ChipMiniLight = ui.Hex(ChipMiniLightHex)
	ChipMiniDark  = ui.Hex(ChipMiniDarkHex)
	ChipLongLight = ui.Hex(ChipLongLightHex)
	ChipLongDark  = ui.Hex(ChipLongDarkHex)
)

// The three shadow/veil alphas the views draw over a surface or an image.
// They are not colours of their own: each is black at the opacity the design
// system asks for, so they live here instead of as literals in a view.
var (
	// Scrim sits under the break field's background image (60% black).
	Scrim = ui.RGBA(0, 0, 0, 0.6)
	// ShadowStrong is the lifted row's shadow (12%).
	ShadowStrong = ui.RGBA(0, 0, 0, 0.12)
	// ShadowSoft is the selected sidebar row's shadow (4%).
	ShadowSoft = ui.RGBA(0, 0, 0, 0.04)
)
