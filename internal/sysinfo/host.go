// SPDX-License-Identifier: GPL-3.0-only
// Copyright (C) 2026 Devill

package sysinfo

import (
	"strings"
)

const dmi = "/sys/class/dmi/id/"

var chassisTypes = map[string]string{
	"1": "Other", "2": "Unknown", "3": "Desktop", "4": "Low Profile Desktop",
	"5": "Pizza Box", "6": "Mini Tower", "7": "Tower", "8": "Portable",
	"9": "Laptop", "10": "Notebook", "11": "Hand Held", "12": "Docking Station",
	"13": "All in One", "14": "Sub Notebook", "15": "Space-saving", "16": "Lunch Box",
	"17": "Main Server Chassis", "18": "Expansion Chassis", "19": "Sub Chassis",
	"20": "Bus Expansion Chassis", "21": "Peripheral Chassis", "22": "RAID Chassis",
	"23": "Rack Mount Chassis", "24": "Sealed-case PC", "25": "Multi-system",
	"26": "CompactPCI", "27": "AdvancedTCA", "28": "Blade", "29": "Blade Enclosure",
	"30": "Tablet", "31": "Convertible", "32": "Detachable", "33": "IoT Gateway",
	"34": "Embedded PC", "35": "Mini PC", "36": "Stick PC",
}

func detectHost(i *Info) bool {
	vendor := readTrim(dmi + "sys_vendor")
	model := readTrim(dmi + "product_name")
	version := readTrim(dmi + "product_version")
	family := readTrim(dmi + "product_family")
	chassis := chassisTypes[readTrim(dmi+"chassis_type")]

	if model == "" {
		if dt := readTrim("/sys/firmware/devicetree/base/model"); dt != "" {
			model = dt
		} else if dt := readTrim("/proc/device-tree/model"); dt != "" {
			model = dt
		}
	}
	if model != "" && vendor == "" {
		switch {
		case strings.Contains(strings.ToLower(model), "raspberry pi"):
			vendor = "Raspberry Pi Foundation"
		case strings.Contains(strings.ToLower(model), "rockchip"):
			vendor = "Rockchip"
		}
	}
	i.Host = Host{Vendor: vendor, Model: model, Version: version, Chassis: chassis, Family: family}
	return model != "" || vendor != ""
}

func detectBoard(i *Info) bool {
	i.Board = Board{
		Vendor:  readTrim(dmi + "board_vendor"),
		Name:    readTrim(dmi + "board_name"),
		Version: readTrim(dmi + "board_version"),
	}
	return i.Board.Name != "" || i.Board.Vendor != ""
}

func detectBIOS(i *Info) bool {
	i.BIOS = BIOS{
		Vendor:  readTrim(dmi + "bios_vendor"),
		Version: readTrim(dmi + "bios_version"),
		Date:    readTrim(dmi + "bios_date"),
	}
	return i.BIOS.Vendor != "" || i.BIOS.Version != ""
}
