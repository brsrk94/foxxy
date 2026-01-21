package main

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

type ThemeType string

const (
	ThemeFoxxy         ThemeType = "Foxxy"
	ThemeMidnight      ThemeType = "Midnight"
	ThemeCherryBlossom ThemeType = "Cherry Blossom"
	ThemeForest        ThemeType = "Forest"
)

type foxxyTheme struct {
	variant ThemeType
}

func (m *foxxyTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	switch m.variant {
	case ThemeMidnight:
		switch name {
		case theme.ColorNameBackground:
			return color.NRGBA{R: 0x0a, G: 0x0a, B: 0x12, A: 0xff}
		case theme.ColorNameForeground:
			return color.NRGBA{R: 0x8a, G: 0x8a, B: 0xe2, A: 0xff}
		case theme.ColorNamePrimary:
			return color.NRGBA{R: 0x5c, G: 0x5c, B: 0xff, A: 0xff}
		}
	case ThemeCherryBlossom:
		switch name {
		case theme.ColorNameBackground:
			return color.NRGBA{R: 0x1a, G: 0x0f, B: 0x0f, A: 0xff}
		case theme.ColorNameForeground:
			return color.NRGBA{R: 0xff, G: 0xb7, B: 0xc5, A: 0xff}
		case theme.ColorNamePrimary:
			return color.NRGBA{R: 0xff, G: 0x69, B: 0xb4, A: 0xff}
		}
	case ThemeForest:
		switch name {
		case theme.ColorNameBackground:
			return color.NRGBA{R: 0x0d, G: 0x1a, B: 0x0d, A: 0xff}
		case theme.ColorNameForeground:
			return color.NRGBA{R: 0x98, G: 0xfb, B: 0x98, A: 0xff}
		case theme.ColorNamePrimary:
			return color.NRGBA{R: 0x22, G: 0x8b, B: 0x22, A: 0xff}
		}
	default: // Foxxy
		if variant == theme.VariantDark {
			switch name {
			case theme.ColorNameBackground:
				return color.NRGBA{R: 0x0f, G: 0x0f, B: 0x12, A: 0xff}
			case theme.ColorNameForeground:
				return color.NRGBA{R: 0xf0, G: 0xf0, B: 0xf5, A: 0xff}
			case theme.ColorNamePrimary:
				return color.NRGBA{R: 0xff, G: 0x5c, B: 0x00, A: 0xff}
			case theme.ColorNameFocus:
				return color.NRGBA{R: 0xff, G: 0x5c, B: 0x00, A: 0x66}
			case theme.ColorNameSelection:
				return color.NRGBA{R: 0xff, G: 0x5c, B: 0x00, A: 0x33}
			case theme.ColorNameButton:
				return color.NRGBA{R: 0x1e, G: 0x1e, B: 0x24, A: 0xff}
			case theme.ColorNameInputBackground:
				return color.NRGBA{R: 0x16, G: 0x16, B: 0x1d, A: 0xff}
			case theme.ColorNameScrollBar:
				return color.NRGBA{R: 0xff, G: 0x5c, B: 0x00, A: 0x99}
			case theme.ColorNameSeparator:
				return color.NRGBA{R: 0x2a, G: 0x2a, B: 0x32, A: 0xff}
			}
		}
	}
	return theme.DefaultTheme().Color(name, variant)
}

func (m *foxxyTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return theme.DefaultTheme().Icon(name)
}

func (m *foxxyTheme) Font(style fyne.TextStyle) fyne.Resource {
	return theme.DefaultTheme().Font(style)
}

func (m *foxxyTheme) Size(name fyne.ThemeSizeName) float32 {
	switch name {
	case theme.SizeNameInputRadius:
		return 12
	case theme.SizeNameSelectionRadius:
		return 12
	case theme.SizeNamePadding:
		return 8
	}
	return theme.DefaultTheme().Size(name)
}
