package scan

import (
	"bytes"
	"context"
	"net/http"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// System returns the backend for this operating system.
func System() Backend {
	return &escl{find: bonjour, client: &http.Client{Timeout: 3 * time.Minute}, retry: time.Second}
}

// bonjour lists eSCL scanners on the local network.
func bonjour(ctx context.Context) ([]Device, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "/usr/bin/dns-sd", "-Z", "_uscan._tcp", "local")
	var out bytes.Buffer
	cmd.Stdout = &out
	_ = cmd.Run() // it runs until stopped
	return parseZone(out.String()), nil
}

var (
	srvLine = regexp.MustCompile(`(?m)^(\S+)\s+SRV\s+\d+\s+\d+\s+(\d+)\s+(\S+?)\.?(?:\s|$)`)
	txtLine = regexp.MustCompile(`(?m)^(\S+)\s+TXT\s+(.*)$`)
	txtPair = regexp.MustCompile(`"((?:[^"\\]|\\.)*)"`)
)

func parseZone(zone string) []Device {
	text := map[string]map[string]string{}
	for _, m := range txtLine.FindAllStringSubmatch(zone, -1) {
		text[m[1]] = map[string]string{}
		for _, p := range txtPair.FindAllStringSubmatch(m[2], -1) {
			k, v, _ := strings.Cut(p[1], "=")
			text[m[1]][strings.ToLower(k)] = strings.ReplaceAll(v, `\`, "")
		}
	}
	var out []Device
	for _, m := range srvLine.FindAllStringSubmatch(zone, -1) {
		t := text[m[1]]
		root := strings.Trim(t["rs"], "/")
		if root == "" {
			root = "eSCL"
		}
		port, err := strconv.Atoi(m[2])
		if err != nil {
			continue
		}
		name := t["ty"]
		if name == "" {
			name = m[3]
		}
		out = append(out, Device{
			ID:     "http://" + m[3] + ":" + strconv.Itoa(port) + "/" + root,
			Name:   name,
			Feeder: strings.Contains(t["is"], "adf"),
			Duplex: strings.EqualFold(t["duplex"], "T"),
		})
	}
	return out
}
