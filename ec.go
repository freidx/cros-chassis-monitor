package main

import (
	"fmt"
	"os"
	"unsafe"

	"golang.org/x/sys/unix"
)

const (
	// RW     Size        EC
	cmd_mac = (3 << 30) | (20 << 16) | (0xEC << 8) | 0

	ec_cmd_chassis_intrusion  = 0x3E09
	ec_cmd_chassis_open_check = 0x3E0F
)

type ec_payload struct {
	Version, Command, Outsize, Insize, Result uint32
	Data                                      [4]byte
}

// Counters kept by the EC in battery backed RAM, so they survive power off.
type intrusion_status struct {
	EverOpened      bool  `json:"ever_opened"`
	CoinBattRemoved bool  `json:"coin_batt_removed"`
	TotalOpens      uint8 `json:"total_opens"`
	OpensWhileOff   uint8 `json:"opens_while_off"`
}

func ec_command(f *os.File, cmd *ec_payload) error {
	_, _, errno := unix.Syscall(unix.SYS_IOCTL, f.Fd(), cmd_mac, uintptr(unsafe.Pointer(cmd)))
	if errno != 0 {
		return errno
	}
	if cmd.Result != 0 {
		return fmt.Errorf("EC returned result %d", cmd.Result)
	}
	return nil
}

func chassis_open(f *os.File) (bool, error) {
	cmd := ec_payload{Command: ec_cmd_chassis_open_check, Insize: 1}
	if err := ec_command(f, &cmd); err != nil {
		return false, err
	}
	return cmd.Data[0] == 1, nil
}

func read_intrusion(f *os.File) (intrusion_status, error) {
	// Zeroed params (clear_magic, clear_chassis_status) means read only.
	cmd := ec_payload{Command: ec_cmd_chassis_intrusion, Outsize: 2, Insize: 4}
	if err := ec_command(f, &cmd); err != nil {
		return intrusion_status{}, err
	}
	return intrusion_status{
		EverOpened:      cmd.Data[0] != 0,
		CoinBattRemoved: cmd.Data[1] != 0,
		TotalOpens:      cmd.Data[2],
		OpensWhileOff:   cmd.Data[3],
	}, nil
}
