//go:build windows

package main

// Durable crash diagnostics (t50u).
//
//   - Window procedures are wrapped with guardProc: a panic is logged with
//     its stack (ai-usage.log + logs/crash-YYYYMMDD-HHMMSS.txt), cached
//     layered surfaces are marked dirty, WM_PAINT is validated so it cannot
//     loop, and the message returns safely.
//   - Fatal runtime errors (which recover cannot catch: exceptions inside a
//     Win32 call, stack overflow, concurrent map writes, out of memory) are
//     written by the Go runtime to logs/crash-pending-<pid>.log through
//     debug.SetCrashOutput, and the process stderr handle points at the same
//     file. On the next start that file becomes crash-YYYYMMDD-HHMMSS.txt.

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"syscall"
)

var (
	pSetStdHandle = syscall.NewLazyDLL("kernel32.dll").NewProc("SetStdHandle")
	pValidateRect = syscall.NewLazyDLL("user32.dll").NewProc("ValidateRect")
	crashOut      *os.File
)

const stdErrorHandle = ^uintptr(11) // STD_ERROR_HANDLE = (DWORD)-12

func initCrashCapture() {
	debug.SetTraceback("all")
	dir := appLogDir()
	if dir == "" {
		return
	}
	for _, f := range adoptPendingCrashOutputs(dir) {
		logApp("previous run ended with a fatal error; report saved to " + f)
	}
	f, err := os.OpenFile(filepath.Join(dir, fmt.Sprintf("crash-pending-%d.log", os.Getpid())), os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
	if err != nil {
		return
	}
	crashOut = f
	if err := debug.SetCrashOutput(f, debug.CrashOptions{}); err != nil {
		logApp("crash capture: SetCrashOutput failed: " + err.Error())
	}
	// GUI-subsystem exe has no console; route stderr (runtime prints) too.
	if pSetStdHandle.Find() == nil {
		call(pSetStdHandle, stdErrorHandle, f.Fd())
	}
	os.Stderr = f
}

// closeCrashCapture removes the empty capture file on a clean exit.
func closeCrashCapture() {
	if crashOut == nil {
		return
	}
	name := crashOut.Name()
	st, err := crashOut.Stat()
	_ = debug.SetCrashOutput(nil, debug.CrashOptions{})
	_ = crashOut.Close()
	crashOut = nil
	if err == nil && st.Size() == 0 {
		_ = os.Remove(name)
	}
}

// guardProc must be deferred directly by a window procedure with a named
// result: defer guardProc("dockProc", hwnd, m, &r)
func guardProc(where string, hwnd uintptr, m uint32, r *uintptr) {
	rec := recover()
	if rec == nil {
		return
	}
	logPanic(fmt.Sprintf("%s msg=%#x", where, m), rec)
	// Leave no half-built state behind: force a clean redraw next time.
	dockSurface.valid = false
	previewSurface.valid = false
	if m == WM_PAINT && hwnd != 0 {
		call(pValidateRect, hwnd, 0)
	}
	*r = 0
}

// goSafe runs fn on a goroutine with panic logging.
func goSafe(where string, fn func()) {
	go func() {
		defer func() {
			if rec := recover(); rec != nil {
				logPanic(where, rec)
			}
		}()
		fn()
	}()
}
