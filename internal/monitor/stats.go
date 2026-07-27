// Package monitor collects OS-level health metrics and sends email alerts.
package monitor

import (
	"errors"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/mackerelio/go-osstat/cpu"
	"github.com/mackerelio/go-osstat/loadavg"
	"github.com/mackerelio/go-osstat/memory"
	"github.com/mackerelio/go-osstat/network"
	"github.com/mackerelio/go-osstat/uptime"
	"github.com/sirupsen/logrus"
)

const DAY = time.Hour * 24

type DiskStats struct {
	Total      uint64
	Used       uint64
	Free       uint64
	Percentage float32
}

type Stats struct {
	Memory           *memory.Stats
	CPU              *cpu.Stats
	LoadAvg          *loadavg.Stats
	Net              *network.Stats
	Disk             DiskStats
	Uptime           time.Duration
	MemoryPercentage float32
	CPUPercentage    float32
	Temperature      float32
	VPNReachable     bool
}

func GetAllStats(temperatureFile string) (Stats, error) {
	var stats Stats
	var err error
	var e error

	stats.Memory, e = getMemoryStats()
	if e != nil {
		err = errors.Join(err, fmt.Errorf("memory: %w", e))
	}
	stats.CPU, e = getCPUStats()
	if e != nil {
		err = errors.Join(err, fmt.Errorf("cpu: %w", e))
	}
	stats.LoadAvg, e = getLoadAvg()
	if e != nil {
		err = errors.Join(err, fmt.Errorf("loadavg: %w", e))
	}
	stats.Net, e = getNetworkStats()
	if e != nil {
		err = errors.Join(err, fmt.Errorf("network: %w", e))
	}
	stats.Uptime, e = getUptime()
	if e != nil {
		err = errors.Join(err, fmt.Errorf("uptime: %w", e))
	}
	stats.Disk, e = getDiskUsage("/")
	if e != nil {
		logrus.Warnf("Failed to read disk usage: %s", e)
	}
	stats.Temperature, e = getBoardTemp(temperatureFile)
	if e != nil {
		logrus.Warnf("Failed to read board temperature: %s", e)
	}

	// Get nice % values (guard against nil pointers)
	if stats.Memory != nil {
		stats.MemoryPercentage = 100 - (float32(stats.Memory.Total-stats.Memory.Used) / float32(stats.Memory.Total) * 100)
	}
	if stats.CPU != nil {
		stats.CPUPercentage = float32(stats.CPU.Total-stats.CPU.Idle) / float32(stats.CPU.Total) * 100
	}

	return stats, err
}

func getMemoryStats() (*memory.Stats, error) {
	return memory.Get()
}

func getCPUStats() (*cpu.Stats, error) {
	return cpu.Get()
}

func getLoadAvg() (*loadavg.Stats, error) {
	return loadavg.Get()
}

func getNetworkStats() (*network.Stats, error) {
	stats, err := network.Get()
	if err != nil {
		return &network.Stats{}, err
	}

	return &stats[0], nil
}

func getUptime() (time.Duration, error) {
	return uptime.Get()
}

// CheckVPN tries a TCP connection to the given host:port to verify VPN reachability.
func CheckVPN(hostPort string) bool {
	dialer := net.Dialer{Timeout: 3 * time.Second}
	conn, err := dialer.Dial("tcp", hostPort)
	if err != nil {
		logrus.Warnf("VPN check failed for %q: %s", hostPort, err)
		return false
	}
	defer func() { _ = conn.Close() }()
	return true
}

func getDiskUsage(path string) (DiskStats, error) {
	var fs syscall.Statfs_t
	if err := syscall.Statfs(path, &fs); err != nil {
		return DiskStats{}, err
	}
	total := fs.Blocks * uint64(fs.Bsize)
	free := fs.Bavail * uint64(fs.Bsize)
	used := total - free
	return DiskStats{
		Total:      total,
		Used:       used,
		Free:       free,
		Percentage: float32(used) / float32(total) * 100,
	}, nil
}

func getBoardTemp(temperatureFile string) (float32, error) {
	rawTemp, err := os.ReadFile(temperatureFile)
	if err != nil {
		return -1, err
	}
	stringTemp := strings.TrimSuffix(string(rawTemp), "\n")
	intFloatTemp, err := strconv.Atoi(stringTemp)
	if err != nil {
		return -1, err
	}
	return float32(intFloatTemp) / 1000, nil
}

func FirstOrDefaultFloat(overrideVal string, defaultVal float32) float32 {
	if overrideVal != "" {
		overrideFlt, err := strconv.ParseFloat(overrideVal, 32)
		if err != nil {
			logrus.Warnf("Failed to parse threshold: %s", err)
			return defaultVal
		}
		return float32(overrideFlt)
	}

	return defaultVal
}

func FirstOrDefault(val string, defaultVal string) string {
	if val == "" {
		return defaultVal
	} else {
		return val
	}
}

// DurationToString returns a stringified version of duration including days
func DurationToString(val time.Duration) string {
	uptimeString := val.String()
	if val >= DAY {
		days := int(val.Hours()) / 24
		hours := val - time.Duration(days)*DAY
		uptimeString = fmt.Sprintf("%dd%s", days, hours)
	}
	return uptimeString
}

// Humanize converts byte length into human friendly string such as 950Bytes or 55.55KB or 22.22MB
func Humanize(lengthInBytes uint64) string {
	length := float64(lengthInBytes)
	switch {
	case length < 1024:
		return fmt.Sprintf("%.2fBytes", length)
	case length/1024 < 1024:
		return fmt.Sprintf("%.2fKB", length/1024)
	case length/1024/1024 < 1024:
		return fmt.Sprintf("%.2fMB", length/1024/1024)
	case length/1024/1024/1024 < 1024:
		return fmt.Sprintf("%.2fGB", length/1024/1024/1024)
	default:
		return fmt.Sprintf("%.2fTB", length/1024/1024/1024/1024)
	}
}
