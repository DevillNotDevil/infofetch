// SPDX-License-Identifier: GPL-3.0-only
// Copyright (C) 2026 Devill

package sysinfo

import "strings"

func detectVM(i *Info) bool {
	osrelease := strings.ToLower(readText("/proc/sys/kernel/osrelease"))
	hay := strings.ToLower(strings.Join([]string{
		i.Host.Vendor, i.Host.Model, i.Host.Version, i.Host.Family,
		i.BIOS.Vendor, i.BIOS.Version, osrelease,
	}, " "))

	set := func(name string) bool { i.VM = name; return true }
	switch {
	case strings.Contains(osrelease, "microsoft-standard-wsl2"):
		return set("WSL2")
	case strings.Contains(hay, "wsl"):
		return set("WSL")
	case strings.Contains(hay, "vmware"):
		return set("VMware")
	case strings.Contains(hay, "virtualbox") || strings.Contains(hay, "innotek"):
		return set("VirtualBox")
	case strings.Contains(hay, "parallels"):
		return set("Parallels")
	case strings.Contains(hay, "xen"):
		return set("Xen")
	case strings.Contains(hay, "bochs"):
		return set("Bochs")
	case strings.Contains(hay, "qemu"):
		return set("QEMU")
	case strings.Contains(hay, "kvm"):
		return set("KVM")
	case strings.Contains(hay, "hyper-v") || strings.Contains(hay, "microsoft corporation virtual machine"):
		return set("Hyper-V")
	case strings.Contains(hay, "openstack"):
		return set("OpenStack")
	case strings.Contains(hay, "amazon ec2"):
		return set("Amazon EC2")
	case strings.Contains(hay, "google compute engine"):
		return set("Google Compute Engine")
	case strings.Contains(hay, "digitalocean"):
		return set("DigitalOcean")
	case strings.Contains(hay, "oracle vm"):
		return set("Oracle VM")
	case strings.Contains(hay, "proxmox"):
		return set("Proxmox")
	case strings.Contains(hay, "bhyve"):
		return set("bhyve")
	case strings.Contains(hay, "utm"):
		return set("UTM")
	}
	if i.CPU.Virtualized {
		return set("Virtual machine")
	}
	return false
}
