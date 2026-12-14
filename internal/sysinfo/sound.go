// SPDX-License-Identifier: GPL-3.0-only
// Copyright (C) 2026 Devill

package sysinfo

import (
	"regexp"
	"strings"
)

var soundCardRE = regexp.MustCompile(`^\s*\d+\s+\[([^\]]*)\]:\s*(\S+)\s*-\s*(.+)$`)

func detectSound(i *Info) bool {
	for _, line := range strings.Split(readText("/proc/asound/cards"), "\n") {
		m := soundCardRE.FindStringSubmatch(line)
		if len(m) == 4 {
			i.Sound.Card = strings.TrimSpace(m[3])
			i.Sound.Driver = strings.TrimSpace(m[2])
			break
		}
	}

	comms := scanComms()
	switch {
	case comms["pipewire"] || comms["pipewire-pulse"]:
		i.Sound.Server = "PipeWire"
	case comms["pulseaudio"]:
		i.Sound.Server = "PulseAudio"
	case len(globFiles("/run/user/*/pulse/native")) > 0:
		i.Sound.Server = "PulseAudio"
	case len(globFiles("/run/user/*/pipewire-0")) > 0:
		i.Sound.Server = "PipeWire"
	case i.Sound.Card != "":
		i.Sound.Server = "ALSA"
	}
	return i.Sound.Card != "" || i.Sound.Server != ""
}
