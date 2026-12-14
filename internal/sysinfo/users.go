// SPDX-License-Identifier: GPL-3.0-only
// Copyright (C) 2026 Devill

package sysinfo

import (
	"encoding/binary"
	"strings"
	"time"
)

// utmp record layout on Linux (384 bytes). Only the stable, documented fields
// are read, which keeps this independent of cgo and libc.
const (
	utmpSize    = 384
	utType      = 0
	utLine      = 8
	utUser      = 44
	utHost      = 76
	userProcess = 7
)

func cstr(b []byte) string {
	if i := strings.IndexByte(string(b), 0); i >= 0 {
		b = b[:i]
	}
	return strings.TrimSpace(string(b))
}

// parseUtmp reads USER_PROCESS records from a utmp blob.
func parseUtmp(data []byte) []UtmpUser {
	var out []UtmpUser
	seen := map[string]bool{}
	for off := 0; off+utmpSize <= len(data); off += utmpSize {
		if binary.NativeEndian.Uint16(data[off+utType:]) != userProcess {
			continue
		}
		user := cstr(data[off+utUser : off+utUser+32])
		line := cstr(data[off+utLine : off+utLine+32])
		host := cstr(data[off+utHost : off+utHost+256])
		if user == "" {
			continue
		}
		key := user + "\x00" + line
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, UtmpUser{User: user, Line: line, Host: host})
	}
	return out
}

func detectUsers(i *Info) bool {
	i.Users = parseUtmp([]byte(readText("/var/run/utmp")))
	if len(i.Users) == 0 && have("who") {
		if out, err := run(300*time.Millisecond, "who"); err == nil {
			var users []UtmpUser
			for _, line := range strings.Split(out, "\n") {
				fields := strings.Fields(line)
				if len(fields) >= 2 {
					users = append(users, UtmpUser{User: fields[0], Line: fields[1]})
				}
			}
			i.Users = users
		}
	}
	return len(i.Users) > 0
}

// UniqueUsers returns usernames in login order, without duplicates.
func UniqueUsers(users []UtmpUser) []string {
	seen := map[string]bool{}
	var out []string
	for _, u := range users {
		if u.User != "" && !seen[u.User] {
			seen[u.User] = true
			out = append(out, u.User)
		}
	}
	return out
}
