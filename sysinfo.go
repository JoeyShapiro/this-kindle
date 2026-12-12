package main

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

type drive struct {
	Name, Path  string
	Total, Free uint64
}

type sysInfo struct {
	Firmware string
	Serial   string
	Hostname string
	Kernel   string

	CPU      string
	Cores    int
	MaxMHz   int
	MemTotal uint64
	MemAvail uint64

	Drives []drive

	Battery  int
	Charging bool

	IP     string
	Uptime time.Duration
}

func gatherSysInfo() *sysInfo {
	s := &sysInfo{Battery: -1}

	s.Firmware = firstLine("/etc/prettyversion.txt")
	if s.Firmware == "" {
		s.Firmware = firstLine("/etc/version.txt")
	}
	s.Firmware, _, _ = strings.Cut(s.Firmware, " on ")
	s.Serial = firstLine("/proc/usid")
	s.Hostname, _ = os.Hostname()
	s.Kernel = firstLine("/proc/sys/kernel/osrelease")

	s.readCPU()
	s.readMem()
	s.readDrives()
	s.readBattery()
	s.IP = wifiIP()

	if f := strings.Fields(firstLine("/proc/uptime")); len(f) > 0 {
		if secs, err := strconv.ParseFloat(f[0], 64); err == nil {
			s.Uptime = time.Duration(secs) * time.Second
		}
	}
	return s
}

func firstLine(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	line, _, _ := strings.Cut(string(b), "\n")
	return strings.TrimSpace(line)
}

func (s *sysInfo) readCPU() {
	f, err := os.Open("/proc/cpuinfo")
	if err != nil {
		return
	}
	defer f.Close()

	var hardware, model string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		k, v, ok := strings.Cut(sc.Text(), ":")
		if !ok {
			continue
		}
		k, v = strings.TrimSpace(k), strings.TrimSpace(v)
		switch k {
		case "processor":
			s.Cores++
		case "Hardware":
			hardware = v
		case "model name", "Processor":
			if model == "" {
				model = v
			}
		}
	}
	s.CPU = hardware
	if s.CPU == "" {
		s.CPU = model
	}

	khz, _ := strconv.Atoi(firstLine("/sys/devices/system/cpu/cpu0/cpufreq/cpuinfo_max_freq"))
	s.MaxMHz = khz / 1000
}

func (s *sysInfo) readMem() {
	f, err := os.Open("/proc/meminfo")
	if err != nil {
		return
	}
	defer f.Close()

	kb := map[string]uint64{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {

		fields := strings.Fields(sc.Text())
		if len(fields) >= 2 {
			n, _ := strconv.ParseUint(fields[1], 10, 64)
			kb[strings.TrimSuffix(fields[0], ":")] = n
		}
	}
	s.MemTotal = kb["MemTotal"] * 1024
	if v, ok := kb["MemAvailable"]; ok {
		s.MemAvail = v * 1024
	} else {
		s.MemAvail = (kb["MemFree"] + kb["Buffers"] + kb["Cached"]) * 1024
	}
}

func (s *sysInfo) readDrives() {
	seen := map[[2]int32]bool{}
	for _, d := range []drive{
		{Name: "User storage", Path: "/mnt/us"},
		{Name: "System", Path: "/"},
		{Name: "Local data", Path: "/var/local"},
	} {
		var st syscall.Statfs_t
		if err := syscall.Statfs(d.Path, &st); err != nil || st.Blocks == 0 {
			continue
		}

		if seen[st.Fsid.X__val] {
			continue
		}
		seen[st.Fsid.X__val] = true

		bs := uint64(st.Bsize)
		d.Total = uint64(st.Blocks) * bs
		d.Free = uint64(st.Bavail) * bs
		s.Drives = append(s.Drives, d)
	}
}

func (s *sysInfo) readBattery() {

	paths, _ := filepath.Glob("/sys/class/power_supply/*/capacity")
	for _, p := range paths {
		dir := filepath.Dir(p)
		if t := firstLine(filepath.Join(dir, "type")); t != "" && t != "Battery" {
			continue
		}
		if n, err := strconv.Atoi(firstLine(p)); err == nil {
			s.Battery = n
			s.Charging = firstLine(filepath.Join(dir, "status")) == "Charging"
			return
		}
	}

	if n, err := strconv.Atoi(lipcGet("com.lab126.powerd", "battLevel")); err == nil {
		s.Battery = n
		s.Charging = lipcGet("com.lab126.powerd", "isCharging") == "1"
	}
}

func lipcGet(service, prop string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "lipc-get-prop", service, prop).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func wifiIP() string {
	ifaces, err := net.Interfaces()
	if err != nil {
		return ""
	}
	for _, ifc := range ifaces {
		if ifc.Flags&net.FlagUp == 0 || ifc.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, _ := ifc.Addrs()
		for _, a := range addrs {
			if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil {
				return n.IP.String()
			}
		}
	}
	return ""
}

func humanBytes(n uint64) string {
	const (
		mb = 1 << 20
		gb = 1 << 30
	)
	switch {
	case n >= 10*gb:
		return fmt.Sprintf("%.0f GB", float64(n)/gb)
	case n >= gb:
		return fmt.Sprintf("%.1f GB", float64(n)/gb)
	default:
		return fmt.Sprintf("%.0f MB", float64(n)/mb)
	}
}

func humanDuration(d time.Duration) string {
	days := int(d.Hours()) / 24
	hours := int(d.Hours()) % 24
	mins := int(d.Minutes()) % 60
	switch {
	case days > 0:
		return fmt.Sprintf("%dd %dh %dm", days, hours, mins)
	case hours > 0:
		return fmt.Sprintf("%dh %dm", hours, mins)
	default:
		return fmt.Sprintf("%dm", mins)
	}
}

func orUnknown(s string) string {
	if s == "" {
		return "Unknown"
	}
	return s
}

func (s *sysInfo) specs() [][2]string {
	cpu := orUnknown(s.CPU)
	cores := "Unknown"
	if s.Cores > 0 {
		cores = strconv.Itoa(s.Cores)
		if s.MaxMHz > 0 {
			cores += fmt.Sprintf(" @ %d MHz", s.MaxMHz)
		}
	}
	mem := "Unknown"
	if s.MemTotal > 0 {
		mem = fmt.Sprintf("%s (%s available)", humanBytes(s.MemTotal), humanBytes(s.MemAvail))
	}
	ip := s.IP
	if ip == "" {
		ip = "Not connected"
	}
	return [][2]string{
		{"Firmware", orUnknown(s.Firmware)},
		{"Serial", orUnknown(s.Serial)},
		{"Processor", cpu},
		{"Cores", cores},
		{"Memory", mem},
		{"Kernel", orUnknown(s.Kernel)},
		{"Hostname", orUnknown(s.Hostname)},
		{"IP address", ip},
		{"Uptime", humanDuration(s.Uptime)},
	}
}
