// SPDX-License-Identifier: GPL-3.0-only
// Copyright (C) 2026 Devill

package sysinfo

import (
	"os"
	"strings"
	"time"
)

func detectLocale(i *Info) bool {
	lang := os.Getenv("LANG")
	lcAll := os.Getenv("LC_ALL")
	source := "$LANG/$LC_ALL"

	if lang == "" && lcAll == "" {
		for _, path := range []string{"/etc/locale.conf", "/etc/default/locale"} {
			kv := parseVars(readText(path))
			if kv["LANG"] != "" || kv["LC_ALL"] != "" {
				lang = firstNonEmpty(kv["LANG"], kv["LC_CTYPE"])
				lcAll = kv["LC_ALL"]
				source = path
				break
			}
		}
	}
	i.Locale = Locale{Lang: lang, LCAll: lcAll, Source: source}
	return lang != "" || lcAll != ""
}

func detectTimezone(i *Info) bool {
	tz := strings.TrimSpace(os.Getenv("TZ"))
	tz = strings.TrimPrefix(tz, ":")

	if tz == "" {
		tz = readTrim("/etc/timezone")
	}
	if tz == "" {
		if link, err := os.Readlink("/etc/localtime"); err == nil {
			const prefix = "/usr/share/zoneinfo/"
			if strings.HasPrefix(link, prefix) {
				tz = strings.TrimPrefix(link, prefix)
			}
		}
	}
	if tz == "" {
		tz = time.Now().Format("MST")
	}
	i.Timezone = tz
	return tz != ""
}
