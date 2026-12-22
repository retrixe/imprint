package ui

import (
	"errors"
	"fmt"
	"image/color"
	"os"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/data/binding"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/widget"
	"github.com/retrixe/imprint/imaging"
)

func formatDevices(devices []imaging.Device) []string {
	stringifiedDevices := make([]string, len(devices))
	for index, device := range devices {
		base := device.Name
		if device.Model == "" {
			stringifiedDevices[index] = base + " (" + device.Size + ")"
		} else {
			stringifiedDevices[index] = base + " (" + device.Model + ", " + device.Size + ")"
		}
	}
	return stringifiedDevices
}

func MainScreen(
	window fyne.Window,
	refreshDevices func(),
	fileState binding.String,
	devicesState binding.Item[[]imaging.Device],
	deviceState binding.String,
) (fyne.CanvasObject, func()) {
	// Controllers
	onFileSelect := func() {
		// TODO: This doesn't use the native dialog unless using `-tags flatpak` build tag
		// Retain sqweek/dialog package on macOS and Windows? And use the flatpak build tag on Linux?
		/* homedir, err := os.UserHomeDir()
		if err != nil {
			homedir = "/"
		}
		filename, err := dialog.File().Title("Select image to flash").SetStartDir(homedir).Filter("Disk image file", "raw", "iso", "img", "dmg").Load()
		if err != nil && err.Error() != "Cancelled" {
			w.Eval("setDialogReact(" + ParseToJsString("Error: "+err.Error()) + ")")
			return
		} else if err == nil {
			stat, err := os.Stat(filename)
			if err != nil {
				w.Eval("setDialogReact(" + ParseToJsString("Error: "+err.Error()) + ")")
			} else if !stat.Mode().IsRegular() {
				w.Eval("setDialogReact(" + ParseToJsString("Error: Select a regular file!") + ")")
			} else { // Send this back to React.
				w.Eval("setFileReact(" + ParseToJsString(filename) + ")")
			}
		} */
		fileDialog := dialog.NewFileOpen(func(reader fyne.URIReadCloser, err error) {
			if err != nil {
				dialog.ShowError(err, window)
			} else if reader != nil {
				stat, err := os.Stat(reader.URI().Path())
				if err != nil {
					dialog.ShowError(err, window)
				} else if !stat.Mode().IsRegular() {
					dialog.ShowError(errors.New("Select a regular file!"), window)
				} else {
					fileState.Set(reader.URI().Path())
				}
			}
		}, window)
		fileDialog.Resize(fyne.NewSize(5120, 2880)) // Set a large size to try fullscreen this
		fileDialog.SetConfirmText("Select")
		fileDialog.SetDismissText("Cancel")
		fileDialog.SetFilter(storage.NewExtensionFileFilter([]string{".raw", ".iso", ".img", ".dmg"}))
		fileDialog.SetTitleText("Select image to flash")
		fileDialog.Show()
	}

	onDeviceRefresh := func() {
		go refreshDevices()
	}

	onFlashClick := func() {
		file, _ := fileState.Get()
		device, _ := deviceState.Get()
		devices, _ := devicesState.Get()
		if file == "" {
			dialog.ShowError(errors.New("Select a disk image to flash to device!"), window)
			return
		} else if device == "" {
			dialog.ShowError(errors.New("Select a device to flash the image to!"), window)
			return
		}
		stat, err := os.Stat(file)
		if err != nil {
			dialog.ShowError(fmt.Errorf("Failed to open disk image: %w", err), window)
			return
		} else if !stat.Mode().IsRegular() {
			dialog.ShowError(errors.New("Select a regular file!"), window)
			return
		}
		var deviceSize int64
		deviceName := device[:strings.Index(device, " (")] // Get the device name before the first " ("
		for _, device := range devices {
			if device.Name == deviceName {
				deviceSize = device.Bytes
				break
			}
		}
		// In the pathological case where the device name is not found, just use 0, it'll error anyway.
		// I wish we could keep the old React/WebView logic where the device size was in the
		// devicesState string list which was already stringified.
		if stat.Size() > deviceSize {
			dialog.ShowError(errors.New("The disk image is too big to fit on the selected drive!"), window)
			return
		}
		// Show confirmation dialog before flashing.
		confirmDialog := dialog.NewConfirm(
			"Do you want to continue?",
			"This operation will WIPE ALL DATA from:\n\n"+device,
			func(confirmed bool) {
				// FIXME: Call flash function
			},
			window,
		)
		confirmDialog.SetConfirmImportance(widget.DangerImportance)
		confirmDialog.Show()
	}

	// View
	step1 := canvas.NewText("Step 1: Select the disk image (.iso, .img, etc) to flash.", nil)

	selectFileButton := widget.NewButton("Select File", onFileSelect)
	selectFileEntry := widget.NewEntryWithData(fileState)
	selectFileEntry.Wrapping = fyne.TextWrapBreak
	selectFileEntry.MultiLine = true
	selectFileEntry.AlwaysShowValidationError = true
	selectFileEntry.Validator = func(s string) error {
		if s != "" {
			stat, err := os.Stat(s)
			if err != nil {
				return err
			} else if !stat.Mode().IsRegular() {
				return errors.New("selected file is not regular")
			}
		}
		return nil
	}
	selectFileContainer := container.NewBorder(nil, nil, selectFileButton, nil, selectFileEntry)

	step1Container := container.NewVBox(step1, selectFileContainer)

	step2 := canvas.NewText("Step 2: Select the device to flash to.", nil)

	devicesSelectInitialValue, _ := devicesState.Get()
	devicesSelect := widget.NewSelectWithData(formatDevices(devicesSelectInitialValue), deviceState)
	devicesSelect.PlaceHolder = "Select a device"
	// Bind devicesState to the select widget with our own listener
	devicesStateListener := binding.NewDataListener(func() {
		devicesSelect.ClearSelected()
		devicesSelectValue, _ := devicesState.Get()
		devicesSelect.SetOptions(formatDevices(devicesSelectValue))
	})
	devicesState.AddListener(devicesStateListener)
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

	return content, func() {
		// Teardown function to unbind widgets and data listeners
		selectFileEntry.Unbind()
		devicesSelect.Unbind()
		devicesState.RemoveListener(devicesStateListener)
	}
}
