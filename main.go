package main

import (
	"fmt"
	"os"
	"os/exec"
	"slices"
	"time"

	"golang.org/x/sys/unix"
)

func main() {
	// If not running as root, exit
	if os.Geteuid() != 0 {
		fmt.Println("Error: Run as root")
		os.Exit(1)
	}

	// Open file for sending requests
	f, err := os.OpenFile("/dev/cros_ec", os.O_RDWR, 0)
	if err != nil {
		fmt.Printf("Error opening /dev/cros_ec: %v\n", err)
		os.Exit(1)
	}
	defer f.Close()

	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "ack":
			ack(f)
		case "status":
			status(f)
		default:
			fmt.Println("Usage: chassis-monitor [ack|status]")
			os.Exit(1)
		}
		return
	}

	monitor(f)
}

func monitor(f *os.File) {
	var last_changes []string
	notified := map[string]bool{}

	for {
		open, err := chassis_open(f)
		if err != nil {
			// note: consider notifying externally
			fmt.Printf("Request failed: %v\n", err)
		} else if open {
			unix.Sync()
			// Power off if chassis is opened.
			if err := unix.Reboot(unix.LINUX_REBOOT_CMD_POWER_OFF); err != nil {
				fmt.Printf("Response failed: %v\n", err)
				// note: consider notifying externally / trying other shutoff attempts
			}
		}

		// Catch opens that happened while off or suspended.
		if changes := check_intrusion(f); len(changes) > 0 {
			msg := alert_message(changes)
			if !slices.Equal(changes, last_changes) {
				fmt.Println(msg)
				exec.Command("wall", msg).Run()
				clear(notified)
			}
			// Retried every loop so users who log in later still get it.
			notify_sessions(msg, notified)
			last_changes = changes
		} else {
			last_changes = nil
		}

		time.Sleep(2 * time.Second)
	}
}

func check_intrusion(f *os.File) []string {
	cur, err := read_intrusion(f)
	if err != nil {
		fmt.Printf("Intrusion read failed: %v\n", err)
		return nil
	}
	base, ok, err := load_baseline()
	if err != nil {
		fmt.Printf("Baseline read failed: %v\n", err)
		return nil
	}
	if !ok {
		// First run, trust the current state.
		fmt.Printf("No baseline, recording current state: %+v\n", cur)
		if err := save_baseline(cur); err != nil {
			fmt.Printf("Baseline write failed: %v\n", err)
		}
		return nil
	}
	return describe_changes(base, cur)
}

func ack(f *os.File) {
	cur, err := read_intrusion(f)
	if err != nil {
		fmt.Printf("Intrusion read failed: %v\n", err)
		os.Exit(1)
	}
	if err := save_baseline(cur); err != nil {
		fmt.Printf("Baseline write failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("Acknowledged, baseline updated.")
}

func status(f *os.File) {
	cur, err := read_intrusion(f)
	if err != nil {
		fmt.Printf("Intrusion read failed: %v\n", err)
		os.Exit(1)
	}
	base, ok, err := load_baseline()
	if err != nil {
		fmt.Printf("Baseline read failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("EC:       %+v\n", cur)
	if !ok {
		fmt.Println("Baseline: none (set on next service start or 'ack')")
		return
	}
	fmt.Printf("Baseline: %+v\n", base)
	if changes := describe_changes(base, cur); len(changes) > 0 {
		fmt.Println(alert_message(changes))
	} else {
		fmt.Println("No changes since last acknowledged.")
	}
}
