package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/fyne-io/terminal"
)

func main() {
	a := app.NewWithID("com.foxxy.terminal")
	a.SetIcon(resourceIconPng)
	a.Settings().SetTheme(&foxxyTheme{variant: ThemeFoxxy})

	w := a.NewWindow("Foxxy Terminal")

	tabs := container.NewDocTabs()

	statusLabel := widget.NewLabel("Ready")

	newTab := func() {
		t := terminal.New()
		go t.RunLocalShell()

		tabItem := container.NewTabItem("Shell", container.NewMax(t))
		tabs.Append(tabItem)
		tabs.Select(tabItem)
		statusLabel.SetText("New shell started")
	}

	var settingsTab *container.TabItem

	tabs.OnClosed = func(t *container.TabItem) {
		if t == settingsTab {
			settingsTab = nil
		}
		if len(tabs.Items) == 0 {
			newTab()
		}
		statusLabel.SetText("Tab closed")
	}

	showSettings := func() {
		if settingsTab != nil {
			tabs.Select(settingsTab)
			return
		}

		contentArea := container.NewMax()

		appearanceSettings := container.NewVBox(
			widget.NewLabelWithStyle("Appearance", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			widget.NewSeparator(),
			container.NewHBox(
				widget.NewLabel("Theme"),
				layout.NewSpacer(),
				widget.NewSelect([]string{"Foxxy", "Midnight", "Cherry Blossom", "Forest", "Light"}, func(s string) {
					switch s {
					case "Foxxy":
						a.Settings().SetTheme(&foxxyTheme{variant: ThemeFoxxy})
					case "Midnight":
						a.Settings().SetTheme(&foxxyTheme{variant: ThemeMidnight})
					case "Cherry Blossom":
						a.Settings().SetTheme(&foxxyTheme{variant: ThemeCherryBlossom})
					case "Forest":
						a.Settings().SetTheme(&foxxyTheme{variant: ThemeForest})
					case "Light":
						a.Settings().SetTheme(theme.DefaultTheme())
					}
				}),
			),
			container.NewHBox(
				widget.NewLabel("Font Size"),
				layout.NewSpacer(),
				widget.NewSlider(8, 24),
			),
		)

		terminalSettings := container.NewVBox(
			widget.NewLabelWithStyle("Terminal", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			widget.NewSeparator(),
			widget.NewCheck("Blinking Cursor", func(b bool) {}),
			widget.NewCheck("Copy on Select", func(b bool) {}),
		)

		hotkeysSettings := container.NewVBox(
			widget.NewLabelWithStyle("Hotkeys", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			widget.NewSeparator(),
			widget.NewLabel("Ctrl + T: New Tab"),
			widget.NewLabel("Ctrl + W: Close Tab"),
			widget.NewLabel("Ctrl + ,: Settings"),
		)

		sidebar := widget.NewList(
			func() int { return 3 },
			func() fyne.CanvasObject { return widget.NewLabel("Category") },
			func(id widget.ListItemID, obj fyne.CanvasObject) {
				labels := []string{"Appearance", "Terminal", "Hotkeys"}
				obj.(*widget.Label).SetText(labels[id])
			},
		)
		sidebar.OnSelected = func(id widget.ListItemID) {
			switch id {
			case 0:
				contentArea.Objects = []fyne.CanvasObject{appearanceSettings}
			case 1:
				contentArea.Objects = []fyne.CanvasObject{terminalSettings}
			case 2:
				contentArea.Objects = []fyne.CanvasObject{hotkeysSettings}
			}
			contentArea.Refresh()
		}
		sidebar.Select(0)

		split := container.NewHSplit(
			container.NewMax(sidebar),
			container.NewPadded(contentArea),
		)
		split.Offset = 0.3

		settingsTab = container.NewTabItemWithIcon("Settings", theme.SettingsIcon(), split)
		tabs.Append(settingsTab)
		tabs.Select(settingsTab)
	}

	// Initial tab
	newTab()

	// Hotkeys
	w.Canvas().AddShortcut(&desktop.CustomShortcut{
		KeyName:  fyne.KeyT,
		Modifier: fyne.KeyModifierControl,
	}, func(shortcut fyne.Shortcut) {
		newTab()
	})

	w.Canvas().AddShortcut(&desktop.CustomShortcut{
		KeyName:  fyne.KeyW,
		Modifier: fyne.KeyModifierControl,
	}, func(shortcut fyne.Shortcut) {
		if len(tabs.Items) > 0 && tabs.Selected() != nil {
			tabs.Remove(tabs.Selected())
		}
	})

	w.Canvas().AddShortcut(&desktop.CustomShortcut{
		KeyName:  fyne.KeyComma,
		Modifier: fyne.KeyModifierControl,
	}, func(shortcut fyne.Shortcut) {
		showSettings()
	})

	toolbar := widget.NewToolbar(
		widget.NewToolbarAction(theme.ContentAddIcon(), func() {
			newTab()
		}),
		widget.NewToolbarSeparator(),
		widget.NewToolbarAction(theme.SettingsIcon(), func() {
			showSettings()
		}),
	)

	header := container.NewHBox(
		container.NewPadded(widget.NewLabelWithStyle("FOXXY", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})),
		layout.NewSpacer(),
		toolbar,
	)

	footer := container.NewHBox(
		container.NewPadded(statusLabel),
		layout.NewSpacer(),
		container.NewPadded(widget.NewLabel("v1.2.0")),
	)

	content := container.NewBorder(header, footer, nil, nil, tabs)

	w.SetContent(content)
	w.Resize(fyne.NewSize(1000, 700))
	w.CenterOnScreen()
	w.ShowAndRun()
}
