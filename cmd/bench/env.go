// The environment lines written at the top of every results file (project document: "CPU model, RAM, Go version and
// OS are written into every results file"). CPU and RAM come from /proc on Linux and read "unknown" elsewhere.

package main

import (
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"
)

func environment() []string {
	return []string{
		"cpu: " + procField("/proc/cpuinfo", "model name"),
		"cores: " + strconv.Itoa(runtime.NumCPU()),
		"ram: " + procField("/proc/meminfo", "MemTotal"),
		"go: " + runtime.Version(),
		"os: " + runtime.GOOS + "/" + runtime.GOARCH,
		"date: " + time.Now().UTC().Format(time.RFC3339),
	}
}

func procField(path, key string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return "unknown"
	}
	for line := range strings.SplitSeq(string(data), "\n") {
		if k, v, ok := strings.Cut(line, ":"); ok && strings.TrimSpace(k) == key {
			return strings.TrimSpace(v)
		}
	}
	return "unknown"
}
