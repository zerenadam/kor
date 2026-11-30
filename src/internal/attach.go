package internal

import (
	"strings"

	"github.com/shirou/gopsutil/v4/process"
)

func Attach_to_roblox() error {
	processes, err := process.Processes()

	if err != nil {
		return err 
	}

	for _, proc := range processes {
		exePath, err := proc.Exe()

		if err != nil {
			continue
		}

		if strings.Contains(exePath, "RobloxPlayer") || strings.Contains(exePath, "Roblox.app")	{
			println(proc.Pid, exePath)
			break
		}
	}
	return nil
}
