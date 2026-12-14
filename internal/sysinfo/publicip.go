// SPDX-License-Identifier: GPL-3.0-only
// Copyright (C) 2026 Devill

package sysinfo

import (
	"io"
	"net"
	"net/http"
	"strings"
	"time"
)

// detectPublicIP is opt-in because it contacts the network.
func detectPublicIP(i *Info) bool {
	client := &http.Client{Timeout: 2 * time.Second}
	for _, endpoint := range []string{
		"https://api.ipify.org",
		"https://icanhazip.com",
	} {
		req, err := http.NewRequest(http.MethodGet, endpoint, nil)
		if err != nil {
			continue
		}
		req.Header.Set("User-Agent", "infofetch/1.0 (system information tool)")
		req.Header.Set("Accept", "text/plain")
		resp, err := client.Do(req)
		if err != nil {
			continue
		}
		body, err := io.ReadAll(io.LimitReader(resp.Body, 256))
		resp.Body.Close()
		if err != nil || resp.StatusCode != http.StatusOK {
			continue
		}
		ip := strings.TrimSpace(string(body))
		if net.ParseIP(ip) != nil {
			i.PublicIP = ip
			return true
		}
	}
	return false
}
