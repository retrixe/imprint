package imaging

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// ErrDeviceValidationFailed is returned when the image on the device is corrupt
var ErrDeviceValidationFailed = errors.New(
	"read/write mismatch, validation of image on device failed")

// ErrReadWriteMismatch is returned if written bytes are not the same as bytes as read.
// Typically caused by target device being too small.
var ErrReadWriteMismatch = errors.New("mismatch between bytes read and written")

// IsDirectoryError is returned if a path that was passed is a directory, but a file was expected.
type IsDirectoryError struct{ Name string }

func (e *IsDirectoryError) Error() string {
	return fmt.Sprintf("the specified file %s is a directory!", e.Name)
}

// NotExistsError is returned if a path that was passed does not point to a valid file or folder.
type NotExistsError struct{ Name string }

func (e *NotExistsError) Error() string {
	return fmt.Sprintf("the specified file %s does not exist!", e.Name)
}

// FormatProgress formats the progress of a dd-like operation.
// There's some minor differences in output with dd, mainly decimal places and kB vs KB.
func FormatProgress(total int64, delta int64, action string, floatPrec bool) string {
	str := strconv.FormatInt(total, 10) + " bytes " +
		"(" + BytesToString(total, false) + ", " + BytesToString(total, true) + ") " + action + ", "
	if floatPrec {
		timeDifference := float64(delta) / 1000
		var speed int64 = 0
		if timeDifference > 0 {
			speed = int64(float64(total) / timeDifference)
		}
		str += strconv.FormatFloat(timeDifference, 'f', 3, 64) + " s, " + BytesToString(speed, false) + "/s"
	} else {
		timeDifference := delta / 1000
		var speed int64 = 0
		if timeDifference > 0 {
			speed = total / timeDifference
		}
		str += strconv.FormatInt(timeDifference, 10) + " s, " + BytesToString(speed, false) + "/s"
	}
	return str
}

// RunDd is a wrapper around the `dd` command. This wrapper behaves
// identically to dd, but accepts stdin input "stop\n".
func RunDd(iff string, of string) error {
	args := []string{"if=" + iff, "of=" + of, "status=progress", "bs=1M"}
	if runtime.GOOS == "linux" {
		args = append(args, "conv=fdatasync")
	}
	cmd := exec.Command("dd", args...)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	go io.Copy(os.Stdout, stdout)
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return err
	}
	go io.Copy(os.Stderr, stderr)
	err = cmd.Start()
	if err != nil {
		return err
	}
	quit := handleStopInput(os.Stdin, func() {
		if cmd.ProcessState == nil {
			cmd.Process.Kill()
		} else {
			os.Exit(0)
		}
	})
	defer func() { quit <- true }()
	err = cmd.Wait()
	if err != nil && cmd.ProcessState.ExitCode() != 0 {
		os.Exit(cmd.ProcessState.ExitCode())
	} else if err != nil {
		return fmt.Errorf("dd command failed! %w", err)
	}
	if runtime.GOOS != "linux" {
		// On macOS, this actually doesn't provide guarantees that data has been committed to the actual
		// storage medium. However, RunDd only exists for experimentatal testing, so whatever.
		if err := SyncAllDisks(); err != nil {
			return fmt.Errorf("failed to sync writes to disk! %w", err)
		}
	}
	return nil
}

// WriteDiskImage is a re-implementation of dd to work cross-platform on Windows as well.
func WriteDiskImage(iff string, of string) error {
	// References to use:
	// https://stackoverflow.com/questions/21032426/low-level-disk-i-o-in-golang
	// https://stackoverflow.com/questions/56512227/how-to-read-and-write-low-level-raw-disk-in-windows-and-go
	quit := handleStopInput(os.Stdin, func() { os.Exit(0) }) // TODO: Don't use exit code 0
	defer func() { quit <- true }()
	src, err := openFile(iff, os.O_RDONLY, 0, "file")
	if err != nil {
		return err
	}
	defer src.Close()
	dest, err := openFile(of, os.O_WRONLY|os.O_EXCL, os.ModePerm, "destination")
	if err != nil {
		return err
	}
	defer dest.Close()
	bs := 4 * 1024 * 1024 // TODO: Allow configurability?
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	startTime := time.Now().UnixMilli()
	var total int64
	buf := make([]byte, bs)
	syncInterval := 4
	for {
		n1, errRead := src.Read(buf)
		if errRead != nil && errRead != io.EOF {
			return fmt.Errorf("encountered error while reading file! %w", errRead)
		}
		n2, err := dest.Write(buf[:n1])
		if err != nil {
			return fmt.Errorf("encountered error while writing to dest! %w", err)
		} else if n2 != n1 {
			return ErrReadWriteMismatch
		}
		total += int64(n1)
		if errRead == io.EOF {
			break
		}
		// Run regular syncs to disk
		syncInterval--
		if syncInterval == 0 {
			err := dest.Sync()
			if err != nil {
				return fmt.Errorf("failed to sync writes to disk! %w", err)
			}
			syncInterval = 4
		}
		select {
		case <-ticker.C:
			print(FormatProgress(total, time.Now().UnixMilli()-startTime, "copied", false) + "\r")
		default:
		}
	}
	// t, _ := io.CopyBuffer(dest, file, buf); total = int(t)
	// FIXME(darwin): This may not work correctly on macOS, F_FULLFSYNC might fail on block devices
	// We may need to investigate calling an ioctl like so:
	// https://github.com/retrixe/ms-sys/commit/508ad4d1dd236cca32ce11f7d3f3847f022f36e2
	err = dest.Sync()
	if err != nil {
		return fmt.Errorf("failed to sync writes to disk! %w", err)
	} else {
		println(FormatProgress(total, time.Now().UnixMilli()-startTime, "copied", true))
	}
	return nil
}

// ValidateDiskImage checks if the block device contents match the given disk image.
func ValidateDiskImage(iff string, of string) error {
	quit := handleStopInput(os.Stdin, func() { os.Exit(0) })
	defer func() { quit <- true }()
	src, err := openFile(iff, os.O_RDONLY, 0, "file")
	if err != nil {
		return err
	}
	defer src.Close()
	dest, err := openFile(of, os.O_RDONLY|os.O_EXCL, os.ModePerm, "destination")
	if err != nil {
		return err
	}
	defer dest.Close()
	bs := 4 * 1024 * 1024 // TODO: Allow configurability?
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	startTime := time.Now().UnixMilli()
	var total int64
	buf1 := make([]byte, bs)
	buf2 := make([]byte, bs)
	for {
		n1, err1 := src.Read(buf1)
		if err1 != nil && err1 != io.EOF {
			return fmt.Errorf("encountered error while validating device! %w", err1)
		}
		n2, err2 := io.ReadFull(dest, buf2[:n1])
		if err2 != nil && err2 != io.EOF && err2 != io.ErrUnexpectedEOF {
			return fmt.Errorf("encountered error while validating device! %w", err2)
		} else if err2 != nil {
			return ErrDeviceValidationFailed
		}
		if !bytes.Equal(buf1[:n1], buf2[:n2]) {
			return ErrDeviceValidationFailed
		}
		total += int64(n1)
		if err1 == io.EOF {
			break
		}
		select {
		case <-ticker.C:
			print(FormatProgress(total, time.Now().UnixMilli()-startTime, "validated", false) + "\r")
		default:
		}
	}
	println(FormatProgress(total, time.Now().UnixMilli()-startTime, "validated", true))
	return nil
}

func openFile(filePath string, flag int, mode fs.FileMode, name string) (*os.File, error) {
	path, err := filepath.Abs(filePath)
	if err != nil {
		return nil, fmt.Errorf("unable to resolve path to %s! %w", name, err)
	}
	fileStat, err := os.Stat(path)
	if err != nil && os.IsNotExist(err) {
		return nil, &NotExistsError{Name: name}
	} else if err != nil {
		return nil, fmt.Errorf("an error occurred while opening %s! %w", name, err)
	} else if fileStat.Mode().IsDir() {
		return nil, &IsDirectoryError{Name: name}
	}
	file, err := os.OpenFile(path, flag, mode)
	if err != nil {
		return nil, fmt.Errorf("an error occurred while opening %s! %w", name, err)
	}
	return file, nil
}

func handleStopInput(input io.Reader, cancel func()) chan bool {
	// FIXME: https://benjamincongdon.me/blog/2020/04/23/Cancelable-Reads-in-Go/
	quit := make(chan bool, 1)
	go (func() {
		reader := bufio.NewReader(input)
		for {
			select {
			case <-quit:
				return
			default:
				text, err := reader.ReadString('\n')
				if strings.TrimSpace(text) == "stop" {
					cancel()
				} else if err != nil {
					return
				}
			}
		}
	})()
	return quit
}
