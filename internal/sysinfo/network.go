// SPDX-License-Identifier: GPL-3.0-only
// Copyright (C) 2026 Devill

package sysinfo

import (
	"net"
	"os"
	"strconv"
	"strings"
	"time"
)

type routeInfo struct {
	iface   string
	gateway string
	metric  int
}

func activeRoute() routeInfo {
	data := readText("/proc/net/route")
	best := routeInfo{metric: 1 << 30}
	for idx, line := range strings.Split(data, "\n") {
		if idx == 0 {
			continue
		}
		f := strings.Fields(line)
		if len(f) < 8 || f[1] != "00000000" {
			continue
		}
		flags, err := strconv.ParseUint(f[3], 16, 32)
		if err != nil || flags&0x1 == 0 {
			continue
		}
		metric, _ := strconv.Atoi(f[6])
		if metric < best.metric {
			best = routeInfo{iface: f[0], gateway: hexIPv4(f[2]), metric: metric}
		}
	}
	return best
}

func hexIPv4(hex string) string {
	n, err := strconv.ParseUint(hex, 16, 32)
	if err != nil {
		return ""
	}
	return net.IPv4(byte(n), byte(n>>8), byte(n>>16), byte(n>>24)).String()
}

func detectNetwork(i *Info) bool {
	route := activeRoute()
	ifaceName := route.iface

	interfaces, _ := net.Interfaces()
	if ifaceName == "" {
		for _, iface := range interfaces {
			if iface.Flags&net.FlagLoopback != 0 || iface.Flags&net.FlagUp == 0 {
				continue
			}
			if isVirtualInterface(iface.Name) {
				continue
			}
			if ipv4, _ := interfaceIPs(&iface); ipv4 != "" {
				ifaceName = iface.Name
				break
			}
		}
	}
	if ifaceName == "" {
		return false
	}

	netInfo := Network{Interface: ifaceName, Gateway: route.gateway}
	if iface, err := net.InterfaceByName(ifaceName); err == nil {
		netInfo.IPv4, netInfo.IPv6 = interfaceIPs(iface)
		netInfo.MAC = iface.HardwareAddr.String()
	}

	if dirExists("/sys/class/net/"+ifaceName+"/wireless") ||
		strings.Contains(readText("/proc/net/wireless"), ifaceName+":") {
		netInfo.Wireless = true
	}
	if speed := readInt("/sys/class/net/" + ifaceName + "/speed"); speed > 0 && speed < 1000000 {
		netInfo.Speed = speed
	}
	if netInfo.Wireless && have("iwgetid") {
		if out, err := run(400*time.Millisecond, "iwgetid", "-r", ifaceName); err == nil {
			if ssid := strings.TrimSpace(firstLine(out)); ssid != "" {
				netInfo.SSID = ssid
			}
		}
	}
	i.Net = netInfo
	return netInfo.IPv4 != "" || netInfo.IPv6 != "" || netInfo.Interface != ""
}

func interfaceIPs(iface *net.Interface) (ipv4, ipv6 string) {
	addrs, err := iface.Addrs()
	if err != nil {
		return "", ""
	}
	var ula string
	for _, addr := range addrs {
		var ip net.IP
		switch v := addr.(type) {
		case *net.IPNet:
			ip = v.IP
		case *net.IPAddr:
			ip = v.IP
		}
		if ip == nil || ip.IsLoopback() || ip.IsLinkLocalUnicast() {
			continue
		}
		if v4 := ip.To4(); v4 != nil {
			if ipv4 == "" {
				ipv4 = v4.String()
			}
			continue
		}
		if ip.IsGlobalUnicast() {
			if strings.HasPrefix(ip.String(), "fc") || strings.HasPrefix(ip.String(), "fd") {
				if ula == "" {
					ula = ip.String()
				}
			} else if ipv6 == "" {
				ipv6 = ip.String()
			}
		}
	}
	if ipv6 == "" {
		ipv6 = ula
	}
	return ipv4, ipv6
}

func isVirtualInterface(name string) bool {
	for _, prefix := range []string{"docker", "veth", "br-", "virbr", "vmnet", "tun", "tap", "wg", "zt", "tailscale"} {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}
	_, err := os.Stat("/sys/class/net/" + name)
	return err != nil
}
