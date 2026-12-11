//go:build darwin

// Command amphetamine keeps a Mac awake by nudging the mouse cursor at a
// configurable interval.
package main

/*
#cgo LDFLAGS: -framework ApplicationServices
#include <ApplicationServices/ApplicationServices.h>
#include <stdlib.h>
#include <time.h>
#include <unistd.h>

static int seedReady = 0;

void moveMouse() {
    // Random seed: only once per process
    if (!seedReady) {
        srandom((unsigned int)(time(NULL) ^ getpid()));
        seedReady = 1;
    }

    // Current cursor position
    CGEventRef current = CGEventCreate(NULL);
    if (current == NULL) {
        return;
    }
    CGPoint pos = CGEventGetLocation(current);
    CFRelease(current);

    // Random offset of 2 to 3 points (signed) on each axis,
    // so it is never 0 and the cursor always really moves
    int dx = (int)(2 + random() % 2) * ((random() % 2) ? 1 : -1);
    int dy = (int)(2 + random() % 2) * ((random() % 2) ? 1 : -1);
    pos.x += dx;
    pos.y += dy;

    CGWarpMouseCursorPosition(pos);

    CGEventRef event = CGEventCreateMouseEvent(NULL, kCGEventMouseMoved, pos, kCGMouseButtonLeft);
    if (event != NULL) {
        CGEventPost(kCGHIDEventTap, event);
        CFRelease(event);
    }
}
*/
import "C"

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const (
	defaultInterval = 360 * time.Second
	minInterval     = 1 * time.Second
	appName         = "amphetamine"
	processName     = "amtop"
	pidFileName     = "amphetamine.pid"
)

// version is overridden at build time with:
//
//	go build -ldflags "-X main.version=<version>"
var version = "dev"

func usage() {
	fmt.Printf("%s %s - keeps your Mac awake by nudging the mouse cursor\n\n", appName, version)
	fmt.Println("Usage:")
	fmt.Printf("  %s [interval]    Toggle on/off (starts if stopped, stops if running)\n", appName)
	fmt.Printf("  %s status        Show whether it is running\n", appName)
	fmt.Printf("  %s -v, --version Show the version\n", appName)
	fmt.Printf("  %s -h, --help    Show this help\n\n", appName)
	fmt.Println("Interval:")
	fmt.Println("  Seconds (e.g. 90) or a duration (e.g. 90s, 2m, 1m30s).")
	fmt.Printf("  Minimum: %s. Default: %s.\n", minInterval, defaultInterval)
	fmt.Println("  Only used when starting; ignored when stopping.")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Printf("  %s          Start with the default interval\n", appName)
	fmt.Printf("  %s 60       Start, moving every 60 seconds\n", appName)
	fmt.Printf("  %s 2m       Start, moving every 2 minutes\n", appName)
	fmt.Printf("  %s          Stop it if it is running\n", appName)
	fmt.Println()
	fmt.Printf("Background process name: %s\n", processName)
}

// parseInterval accepts plain seconds ("90") or a Go duration ("2m", "1m30s").
func parseInterval(s string) (time.Duration, error) {
	var d time.Duration
	if secs, err := strconv.Atoi(s); err == nil {
		d = time.Duration(secs) * time.Second
	} else if parsed, err := time.ParseDuration(s); err == nil {
		d = parsed
	} else {
		return 0, fmt.Errorf("invalid interval %q", s)
	}
	if d < minInterval {
		return 0, fmt.Errorf("interval must be at least %s", minInterval)
	}
	return d, nil
}

func getPIDFilePath() string {
	return filepath.Join(os.TempDir(), pidFileName)
}

func getProcessBinaryPath() string {
	return filepath.Join(os.TempDir(), processName)
}

func cleanup() {
	_ = os.Remove(getPIDFilePath())
	_ = os.Remove(getProcessBinaryPath())
}

// copyFile copies src to dst with executable permissions.
func copyFile(src, dst string) error {
	_ = os.Remove(dst)

	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0755)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

func loopWorker(interval time.Duration) {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGTERM, syscall.SIGINT)

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	C.moveMouse()

	for {
		select {
		case <-ticker.C:
			C.moveMouse()
		case <-sigChan:
			cleanup()
			os.Exit(0)
		}
	}
}

func getRunningPID() int {
	data, err := os.ReadFile(getPIDFilePath())
	if err != nil {
		return 0
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil || pid <= 0 {
		return 0
	}
	process, err := os.FindProcess(pid)
	if err != nil {
		return 0
	}
	if err := process.Signal(syscall.Signal(0)); err != nil {
		return 0
	}
	return pid
}

func start(interval time.Duration) {
	exe, err := os.Executable()
	if err != nil {
		fmt.Println("Error getting executable:", err)
		os.Exit(1)
	}

	// Copy the binary under the process name so it shows up as "amtop"
	daemonPath := getProcessBinaryPath()
	if err := copyFile(exe, daemonPath); err != nil {
		fmt.Println("Error preparing background binary:", err)
		os.Exit(1)
	}

	// The interval is passed to the daemon in whole seconds
	secs := strconv.Itoa(int(interval / time.Second))
	cmd := exec.Command(daemonPath, "_daemon", secs)
	cmd.Args[0] = processName
	// Detach the process from the terminal so it survives closing it
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		_ = os.Remove(daemonPath)
		fmt.Println("Error starting background process:", err)
		os.Exit(1)
	}

	if err := os.WriteFile(getPIDFilePath(), []byte(strconv.Itoa(cmd.Process.Pid)), 0644); err != nil {
		fmt.Println("Error saving PID file:", err)
		os.Exit(1)
	}

	fmt.Printf("☕ %s enabled (%s, PID %d, every %s).\n", appName, processName, cmd.Process.Pid, interval)
}

func stop(pid int) {
	if proc, err := os.FindProcess(pid); err == nil {
		_ = proc.Signal(syscall.SIGTERM)
	}
	cleanup()
	fmt.Printf("%s disabled (%s, PID %d).\n", appName, processName, pid)
}

func status() {
	if pid := getRunningPID(); pid > 0 {
		fmt.Printf("%s is running (%s, PID %d).\n", appName, processName, pid)
	} else {
		fmt.Printf("%s is stopped.\n", appName)
	}
}

func main() {
	args := os.Args[1:]

	if len(args) > 0 {
		switch args[0] {
		case "_daemon":
			interval := defaultInterval
			if len(args) > 1 {
				if d, err := parseInterval(args[1]); err == nil {
					interval = d
				}
			}
			loopWorker(interval)
			return
		case "status":
			status()
			return
		case "-v", "--version", "version":
			fmt.Printf("%s %s\n", appName, version)
			return
		case "-h", "--help", "help":
			usage()
			return
		}
	}

	interval := defaultInterval
	if len(args) > 0 {
		d, err := parseInterval(args[0])
		if err != nil {
			fmt.Println("Error:", err)
			usage()
			os.Exit(1)
		}
		interval = d
	}

	// Toggle mode: if it is running, stop it; otherwise, start it
	if pid := getRunningPID(); pid > 0 {
		stop(pid)
	} else {
		start(interval)
	}
}
