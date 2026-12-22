package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/data/binding"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
	"github.com/retrixe/imprint/imaging"
)

func ProgressScreen(
	window fyne.Window,
	refreshDevices func(),
	fileState binding.String,
	devicesState binding.Item[[]imaging.Device],
	deviceState binding.String,
) fyne.CanvasObject {
	// Controller
	cancelFlash := func() {
		// Show confirmation dialog before cancelling the flash.
		confirmDialog := dialog.NewConfirm(
			"Do you want to cancel flashing?",
			// FIXME
			"This will render the device {FIXME} unusable.\nYou must reformat the device to use it again.",
			func(confirmed bool) {
				// FIXME: Cancel flash process
			},
			window,
		)
		confirmDialog.SetConfirmImportance(widget.DangerImportance)
		confirmDialog.SetConfirmText("Yes, I want to cancel")
		confirmDialog.Show()
	}

	// View
	progressHeader := canvas.NewText("Flashing in progress...", color.White) // FIXME
	progressHeader.TextSize = 24
	progressHeader.TextStyle.Bold = true
	progressBar := widget.NewProgressBar()                                 // FIXME: Bind progress
	progressText := canvas.NewText("Flashing in progress...", color.White) // FIXME
	progressText.TextSize = 16
	progressText.TextStyle.Bold = true
	progressContainer := container.New(layout.NewCustomPaddedVBoxLayout(12),
		progressHeader, progressBar, progressText)

	sourceImageLabel := canvas.NewText("Source Image: ", color.White) // FIXME
	sourceImageLabel.TextSize = 16
	sourceImageLabel.TextStyle.Bold = true
	targetDeviceLabel := canvas.NewText("Target Device: ", color.White) // FIXME
	targetDeviceLabel.TextSize = 16
	targetDeviceLabel.TextStyle.Bold = true
	flashInformationContainer := container.NewVBox(sourceImageLabel, targetDeviceLabel)

	// FIXME
	noteLabel := canvas.NewText("Note: Do not remove the external drive or shut down the computer during the write process.", color.White)

	dismissButton := widget.NewButton("Cancel Flash", cancelFlash) // FIXME
	dismissContainer := container.NewHBox(layout.NewSpacer(), dismissButton)

	minWidth := canvas.NewRectangle(color.Transparent)
	minWidth.SetMinSize(fyne.NewSize(540, 0))
	content := container.NewCenter(container.NewPadded(
		minWidth, container.New(layout.NewCustomPaddedVBoxLayout(24),
			progressContainer, flashInformationContainer, noteLabel, dismissContainer),
	))

	return content
}
