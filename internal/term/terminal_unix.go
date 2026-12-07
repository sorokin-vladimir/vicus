//go:build !windows

package term

import (
	"os"
	"os/signal"
	"syscall"
)

// enableVT is a no-op: Unix terminals speak escape sequences already.
func enableVT(*os.File) error { return nil }

// watchResize forwards SIGWINCH to ch until the returned stop is called.
func watchResize(ch chan struct{}) (stop func()) {
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGWINCH)
	done := make(chan struct{})
	go func() {
		for {
			select {
			case <-sig:
				select {
				case ch <- struct{}{}:
				default:
				}
			case <-done:
				return
			}
		}
	}()
	return func() { signal.Stop(sig); close(done) }
}
