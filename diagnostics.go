package main

// Lightweight local diagnostic log. No quotas, account names, desktop pixels,
// cursor coordinates, or identifying information are recorded.
import (
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"sort"
	"sync"
	"time"
)

var traceMu sync.Mutex

func appLogDir() string {
	base, err := os.UserConfigDir()
	if err != nil || base == "" {
		return ""
	}
	dir := filepath.Join(base, "AIQuotaFloat", "logs")
	if os.MkdirAll(dir, 0700) != nil {
		return ""
	}
	return dir
}

func logApp(event string) {
	traceMu.Lock()
	defer traceMu.Unlock()
	dir := appLogDir()
	if dir == "" {
		return
	}
	path := filepath.Join(dir, "ai-usage.log")
	if st, err := os.Stat(path); err == nil && st.Size() > 256*1024 {
		_ = os.Rename(path, path+".old")
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return
	}
	defer f.Close()
	_, _ = fmt.Fprintf(f, "%s %s\n", time.Now().Format("2006-01-02 15:04:05"), event)
}

// panicReports caps how many crash-*.txt files one run writes, so a
// repeating fault cannot flood the disk.
var panicReports int

// logPanic records a recovered panic with its stack in ai-usage.log and in
// logs/crash-YYYYMMDD-HHMMSS.txt (the file the user can send us).
func logPanic(where string, rec any) {
	stack := debug.Stack()
	logApp(fmt.Sprintf("PANIC %s: %v\n%s", where, rec, stack))
	panicReports++
	if panicReports > 5 {
		return
	}
	writeCrashReport(fmt.Sprintf("AI用量 %s recovered panic in %s\n%v\n\n%s", appBuildTag, where, rec, stack))
}

// appBuildTag identifies the build in crash reports.
const appBuildTag = "t51u"

const maxCrashFiles = 8

// writeCrashReport writes logs/crash-YYYYMMDD-HHMMSS.txt and prunes old ones.
func writeCrashReport(body string) string {
	dir := appLogDir()
	if dir == "" {
		return ""
	}
	name := crashFileName(dir, time.Now())
	_ = os.WriteFile(name, []byte(body), 0600)
	pruneCrashFiles(dir, maxCrashFiles)
	return name
}

func crashFileName(dir string, t time.Time) string {
	base := filepath.Join(dir, "crash-"+t.Format("20060102-150405"))
	name := base + ".txt"
	for i := 2; i < 50; i++ {
		if _, err := os.Stat(name); err != nil {
			break
		}
		name = fmt.Sprintf("%s-%d.txt", base, i)
	}
	return name
}

// pruneCrashFiles keeps only the newest keep crash-*.txt files.
func pruneCrashFiles(dir string, keep int) {
	m, _ := filepath.Glob(filepath.Join(dir, "crash-*.txt"))
	if len(m) <= keep {
		return
	}
	sort.Strings(m) // names sort by timestamp
	for _, f := range m[:len(m)-keep] {
		_ = os.Remove(f)
	}
}

// adoptPendingCrashOutputs turns the fatal-error capture files of earlier
// runs (crash-pending-<pid>.log, written by the Go runtime via
// debug.SetCrashOutput) into crash-*.txt reports. Empty ones are removed;
// files still held open by a running instance cannot be renamed/removed
// and are left alone.
func adoptPendingCrashOutputs(dir string) []string {
	var adopted []string
	m, _ := filepath.Glob(filepath.Join(dir, "crash-pending-*.log"))
	for _, f := range m {
		st, err := os.Stat(f)
		if err != nil {
			continue
		}
		if st.Size() == 0 {
			_ = os.Remove(f)
			continue
		}
		dst := crashFileName(dir, st.ModTime())
		if os.Rename(f, dst) == nil {
			adopted = append(adopted, dst)
		}
	}
	if len(adopted) > 0 {
		pruneCrashFiles(dir, maxCrashFiles)
	}
	return adopted
}

func traceEvent(event string) {
	logApp(event)
}
