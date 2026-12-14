// SPDX-License-Identifier: GPL-3.0-only
// Copyright (C) 2026 Devill

package sysinfo

import (
	"path/filepath"
	"sort"
	"strings"
	"time"
)

func detectBatteries(i *Info) bool {
	dirs, _ := filepath.Glob("/sys/class/power_supply/*")
	sort.Strings(dirs)

	for _, dir := range dirs {
		kind := readTrim(filepath.Join(dir, "type"))
		capacity := float64(readInt(filepath.Join(dir, "capacity")))
		if kind != "Battery" && capacity == 0 {
			continue
		}
		b := Battery{
			Name:           filepath.Base(dir),
			Status:         readTrim(filepath.Join(dir, "status")),
			Technology:     readTrim(filepath.Join(dir, "technology")),
			Capacity:       capacity,
			EnergyNow:      float64(readInt(filepath.Join(dir, "energy_now"))),
			EnergyFull:     float64(readInt(filepath.Join(dir, "energy_full"))),
			DesignCapacity: float64(readInt(filepath.Join(dir, "energy_full_design"))),
			PowerNow:       float64(readInt(filepath.Join(dir, "power_now"))),
			Voltage:        float64(readInt(filepath.Join(dir, "voltage_now"))),
			Cycles:         int(readInt(filepath.Join(dir, "cycle_count"))),
		}
		// Many laptops expose charge (µAh) instead of energy (µWh).
		if b.EnergyNow == 0 || b.EnergyFull == 0 {
			chargeNow := float64(readInt(filepath.Join(dir, "charge_now")))
			chargeFull := float64(readInt(filepath.Join(dir, "charge_full")))
			chargeDesign := float64(readInt(filepath.Join(dir, "charge_full_design")))
			volt := b.Voltage
			if volt == 0 {
				volt = float64(readInt(filepath.Join(dir, "voltage_min_design")))
			}
			if chargeNow > 0 && volt > 0 {
				b.EnergyNow = chargeNow * volt / 1e6
			}
			if chargeFull > 0 && volt > 0 {
				b.EnergyFull = chargeFull * volt / 1e6
			}
			if chargeDesign > 0 && volt > 0 {
				b.DesignCapacity = chargeDesign * volt / 1e6
			}
		}
		if b.PowerNow == 0 {
			current := float64(readInt(filepath.Join(dir, "current_now")))
			if current > 0 && b.Voltage > 0 {
				b.PowerNow = current * b.Voltage / 1e6
			}
		}
		if b.DesignCapacity > 0 && b.EnergyFull > 0 {
			b.Health = b.EnergyFull / b.DesignCapacity * 100
		}
		if b.Capacity == 0 && b.EnergyFull > 0 {
			b.Capacity = b.EnergyNow / b.EnergyFull * 100
		}
		if strings.EqualFold(b.Status, "Discharging") && b.PowerNow > 0 && b.EnergyNow > 0 {
			hours := b.EnergyNow / b.PowerNow
			b.TimeLeft = time.Duration(hours * float64(time.Hour))
		}
		i.Batteries = append(i.Batteries, b)
	}
	return len(i.Batteries) > 0
}

func detectAC(i *Info) bool {
	dirs, _ := filepath.Glob("/sys/class/power_supply/*")
	sort.Strings(dirs)
	var best *ACPower
	for _, dir := range dirs {
		kind := readTrim(filepath.Join(dir, "type"))
		onlineFile := filepath.Join(dir, "online")
		if kind != "Mains" && kind != "USB" && kind != "USB_PD" && !fileExists(onlineFile) {
			continue
		}
		if !fileExists(onlineFile) {
			continue
		}
		ac := &ACPower{
			Name:   filepath.Base(dir),
			Type:   kind,
			Online: readInt(onlineFile) == 1,
		}
		if best == nil || (ac.Online && !best.Online) || (kind == "Mains" && best.Type != "Mains") {
			best = ac
		}
	}
	if best == nil {
		return false
	}
	i.AC = best
	return true
}
