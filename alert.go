package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"strings"
)

const (
	state_dir     = "/var/lib/chassis-monitor"
	baseline_path = state_dir + "/baseline.json"
)

func load_baseline() (intrusion_status, bool, error) {
	var b intrusion_status
	data, err := os.ReadFile(baseline_path)
	if os.IsNotExist(err) {
		return b, false, nil
	}
	if err != nil {
		return b, false, err
	}
	return b, true, json.Unmarshal(data, &b)
}

func save_baseline(s intrusion_status) error {
	if err := os.MkdirAll(state_dir, 0700); err != nil {
		return err
	}
	data, _ := json.Marshal(s)
	tmp := baseline_path + ".tmp"
	if err := os.WriteFile(tmp, data, 0600); err != nil {
		return err
	}
	return os.Rename(tmp, baseline_path)
}

// Describes what changed since the baseline, empty if nothing did.
// Any change counts, including counters going backwards (BBRAM reset).
func describe_changes(base, cur intrusion_status) []string {
	var out []string
	if cur.OpensWhileOff != base.OpensWhileOff {
		out = append(out, fmt.Sprintf("opened while powered off (count %d -> %d)", base.OpensWhileOff, cur.OpensWhileOff))
	}
	if cur.TotalOpens-cur.OpensWhileOff != base.TotalOpens-base.OpensWhileOff {
		out = append(out, fmt.Sprintf("opened while powered on or suspended (total %d -> %d)", base.TotalOpens, cur.TotalOpens))
	}
	if cur.CoinBattRemoved && !base.CoinBattRemoved {
		out = append(out, "RTC coin battery was removed")
	}
	return out
}

func alert_message(changes []string) string {
	return "Chassis tampering detected since last acknowledged:\n- " +
		strings.Join(changes, "\n- ") +
		"\nIf this wasn't you, something may be up. Run 'sudo chassis-monitor ack' to acknowledge."
}

// Sends a desktop notification to each logged in user that hasn't had one yet.
func notify_sessions(msg string, notified map[string]bool) {
	buses, _ := filepath.Glob("/run/user/*/bus")
	for _, bus := range buses {
		uid := filepath.Base(filepath.Dir(bus))
		if notified[uid] {
			continue
		}
		u, err := user.LookupId(uid)
		if err != nil {
			continue
		}
		err = exec.Command("runuser", "-u", u.Username, "--",
			"env", "DBUS_SESSION_BUS_ADDRESS=unix:path="+bus,
			"notify-send", "-u", "critical", "-a", "Chassis Monitor",
			"Chassis was opened", msg).Run()
		if err != nil {
			fmt.Printf("Notify %s failed: %v\n", u.Username, err)
			continue
		}
		notified[uid] = true
	}
}
