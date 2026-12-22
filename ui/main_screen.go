package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/data/binding"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

func MainScreen(fileState binding.String) fyne.CanvasObject {
	// Controllers
	onFileSelect := func() {
		// FIXME
	}

	onDeviceSelect := func(device string) {
		// FIXME
	}

	onDeviceRefresh := func() {
		// FIXME
	}

	onFlashClick := func() {
		// FIXME
	}

	/*onFlashConfirm := func() {
	// FIXME
	}*/

	// View
	step1 := canvas.NewText("Step 1: Select the disk image (.iso, .img, etc) to flash.", nil)

	selectFileButton := widget.NewButton("Select File", onFileSelect)
	selectFileEntry := widget.NewEntryWithData(fileState)
	selectFileEntry.Wrapping = fyne.TextWrapBreak
	selectFileEntry.MultiLine = true
	selectFileContainer := container.NewBorder(nil, nil, selectFileButton, nil, selectFileEntry)

	step1Container := container.NewVBox(step1, selectFileContainer)

	step2 := canvas.NewText("Step 2: Select the device to flash to.", nil)

	devicesSelect := widget.NewSelect([]string{}, onDeviceSelect)
	refreshDevicesButton := widget.NewButton("Refresh", onDeviceRefresh)
	selectDeviceContainer := container.NewBorder(nil, nil, nil, refreshDevicesButton, devicesSelect)

	step2Container := container.NewVBox(step2, selectDeviceContainer)

	flashButton := widget.NewButton("Flash", onFlashClick)
	step3Container := container.NewHBox(layout.NewSpacer(), flashButton)

	minWidth := canvas.NewRectangle(color.Transparent)
	minWidth.SetMinSize(fyne.NewSize(540, 0))
	content := container.NewCenter(container.NewPadded(
		minWidth, container.New(layout.NewCustomPaddedVBoxLayout(32),
			step1Container, step2Container, step3Container),
	))

	return content
}
