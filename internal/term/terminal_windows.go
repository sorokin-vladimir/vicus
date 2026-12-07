//go:build windows

package term

import (
	"os"

	"golang.org/x/sys/windows"
)

// enableVT turns on escape-sequence processing for the console; Windows
// Terminal supports it, the legacy console host is not a target.
func enableVT(out *os.File) error {
	h := windows.Handle(out.Fd())
	var mode uint32
	if err := windows.GetConsoleMode(h, &mode); err != nil {
		return err
	}
	return windows.SetConsoleMode(h, mode|windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING|windows.DISABLE_NEWLINE_AUTO_RETURN)
}

// watchResize does nothing: Windows has no SIGWINCH, so the loop polls the
// size at every wake.
func watchResize(chan struct{}) (stop func()) { return func() {} }
