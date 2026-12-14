// SPDX-License-Identifier: GPL-3.0-only
// Copyright (C) 2026 Devill

package sysinfo

import (
	"os"
	"runtime"
	"strings"
)

// detectOS fills i.OS from os-release, with Android/Termux overrides.
func detectOS(i *Info) bool {
	kv := loadVars("/etc/os-release", "/usr/lib/os-release")
	if len(kv) == 0 {
		kv = map[string]string{}
		lsb := loadVars("/etc/lsb-release")
		if lsb["DISTRIB_ID"] != "" {
			kv["NAME"] = lsb["DISTRIB_ID"]
			kv["PRETTY_NAME"] = strings.TrimSpace(lsb["DISTRIB_DESCRIPTION"])
			kv["ID"] = strings.ToLower(lsb["DISTRIB_ID"])
			kv["VERSION_ID"] = lsb["DISTRIB_RELEASE"]
			kv["VERSION"] = lsb["DISTRIB_RELEASE"]
			kv["VERSION_CODENAME"] = lsb["DISTRIB_CODENAME"]
		}
	}

	arch := archName(runtime.GOARCH)
	i.OS = OS{
		Name:      kv["NAME"],
		Pretty:    kv["PRETTY_NAME"],
		ID:        strings.ToLower(kv["ID"]),
		Like:      strings.ToLower(kv["ID_LIKE"]),
		Version:   kv["VERSION"],
		VersionID: kv["VERSION_ID"],
		Variant:   kv["VARIANT"],
		Codename:  firstNonEmpty(kv["VERSION_CODENAME"], kv["UBUNTU_CODENAME"]),
		BuildID:   kv["BUILD_ID"],
		ANSI:      kv["ANSI_COLOR"],
		HomeURL:   kv["HOME_URL"],
		Logo:      strings.ToLower(kv["LOGO"]),
		Arch:      arch,
	}

	// Termux reports itself as Android; make that obvious and useful.
	if tv := os.Getenv("TERMUX_VERSION"); tv != "" {
		ver := strings.TrimPrefix(tv, "v")
		i.OS = OS{
			Name:    "Android",
			Pretty:  "Android " + ver + " (Termux)",
			ID:      "termux",
			Like:    "android",
			Version: ver,
			Arch:    arch,
			Logo:    "termux",
		}
		return true
	}

	// Android has no os-release; build.prop is the canonical source.
	if i.OS.Pretty == "" {
		if bp := parseVars(readText("/system/build.prop")); len(bp) > 0 {
			ver := bp["ro.build.version.release"]
			i.OS = OS{
				Name:    "Android",
				Pretty:  strings.TrimSpace("Android " + ver),
				ID:      "android",
				Version: ver,
				Arch:    arch,
				Logo:    "android",
			}
			return true
		}
	}

	if i.OS.Pretty == "" {
		if i.OS.Name != "" {
			i.OS.Pretty = strings.TrimSpace(i.OS.Name + " " + i.OS.Version)
		} else {
			i.OS.Pretty = prettyPlatform()
			i.OS.Name = i.OS.Pretty
			i.OS.ID = runtime.GOOS
		}
	}
	if i.OS.ID == "" {
		i.OS.ID = runtime.GOOS
	}
	if i.OS.Logo == "" {
		i.OS.Logo = i.OS.ID
	}
	return i.OS.Pretty != ""
}

func prettyPlatform() string {
	switch runtime.GOOS {
	case "linux":
		return "Linux"
	case "darwin":
		return "macOS"
	case "windows":
		return "Windows"
	case "freebsd":
		return "FreeBSD"
	case "openbsd":
		return "OpenBSD"
	case "netbsd":
		return "NetBSD"
	default:
		if runtime.GOOS == "" {
			return "Unknown"
		}
		return strings.ToUpper(runtime.GOOS[:1]) + runtime.GOOS[1:]
	}
}

// distroIDs returns the OS id and every ID_LIKE token, best match first.
func (i *Info) distroIDs() []string {
	ids := []string{i.OS.Logo, i.OS.ID}
	for _, part := range strings.Fields(i.OS.Like) {
		ids = append(ids, part)
	}
	for _, part := range strings.Split(i.OS.Like, ",") {
		part = strings.TrimSpace(part)
		if part != "" {
			ids = append(ids, part)
		}
	}
	return ids
}
