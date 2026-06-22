package podman

import (
	"fmt"
	"sort"
	"strings"
)

type Snapshot struct {
	Containers []Container
	System     System
	Warnings   []string
	Demo       bool
}

type Container struct {
	ID         string
	Name       string
	Image      string
	State      string
	Status     string
	Ports      string
	Created    string
	CreatedAt  string
	StartedAt  string
	RunningFor string
	Command    string
	Entrypoint string
	WorkingDir string
	PID        int
	Labels     map[string]string
	EnvKeys    []string
	Networks   []NetworkAttachment
	Mounts     []Mount
	Stats      ContainerStats
}

type NetworkAttachment struct {
	Name      string
	IP        string
	Gateway   string
	Aliases   []string
	Mac       string
	NetworkID string
}

type Mount struct {
	Type        string
	Name        string
	Source      string
	Destination string
	Mode        string
	RW          bool
}

type ContainerStats struct {
	CPUPercent float64
	CPU        string
	MemUsage   string
	MemPercent string
	NetIO      string
	BlockIO    string
	PIDs       string
}

type System struct {
	Connection string
	OS         string
	Kernel     string
	Arch       string
	Version    string
	CPUs       int
}

func (c Container) ShortID(n int) string {
	return ShortID(c.ID, n)
}

func (c Container) IsRunning() bool {
	state := strings.ToLower(c.State)
	status := strings.ToLower(c.Status)
	return strings.Contains(state, "running") || strings.HasPrefix(status, "up ") || status == "running"
}

func (c Container) DisplayCommand() string {
	parts := []string{}
	if strings.TrimSpace(c.Entrypoint) != "" {
		parts = append(parts, c.Entrypoint)
	}
	if strings.TrimSpace(c.Command) != "" {
		parts = append(parts, c.Command)
	}
	if len(parts) == 0 {
		return "-"
	}
	return strings.Join(parts, " ")
}

func (c Container) StatusLabel() (string, string) {
	if c.RunningFor != "" {
		return "Running", c.RunningFor
	}
	if c.Status != "" {
		return "Running", c.Status
	}
	return "Running", "active"
}

func (c Container) UsageClues() []string {
	var clues []string
	add := func(s string) {
		s = strings.TrimSpace(s)
		if s == "" || s == "-" {
			return
		}
		for _, existing := range clues {
			if existing == s {
				return
			}
		}
		clues = append(clues, s)
	}

	if project := firstLabel(c.Labels,
		"com.docker.compose.project",
		"io.podman.compose.project",
		"podman-compose.project",
	); project != "" {
		if service := firstLabel(c.Labels,
			"com.docker.compose.service",
			"io.podman.compose.service",
			"podman-compose.service",
		); service != "" {
			add("compose " + project + " / " + service)
		} else {
			add("compose project " + project)
		}
	}

	if c.Ports != "" && c.Ports != "-" {
		add("published " + c.Ports)
	}

	if strings.Contains(strings.ToLower(c.Name+" "+c.Image), "mcp") {
		add("MCP-looking name/image")
	}
	for _, key := range sortedLabelKeys(c.Labels) {
		value := c.Labels[key]
		if containsMCP(key) || containsMCP(value) {
			add("MCP label " + key + "=" + value)
		}
	}
	for _, key := range c.EnvKeys {
		if containsMCP(key) {
			add("MCP env key " + key)
		}
	}
	for _, network := range c.Networks {
		if len(network.Aliases) > 0 {
			add("network alias " + network.Name + ": " + strings.Join(network.Aliases, ", "))
		}
	}
	for _, mount := range c.Mounts {
		sourceDest := strings.ToLower(mount.Source + " " + mount.Destination)
		if strings.Contains(sourceDest, ".sock") || strings.Contains(sourceDest, "socket") {
			add("socket mount " + mount.Source + " -> " + mount.Destination)
		}
	}

	if len(clues) == 0 {
		add("no compose/MCP labels or published ports found")
	}
	if len(clues) > 8 {
		return clues[:8]
	}
	return clues
}

func (c Container) SummaryLine() string {
	_, detail := c.StatusLabel()
	if c.Stats.MemUsage != "" {
		return fmt.Sprintf("%s  %s", detail, c.Stats.MemUsage)
	}
	return detail
}

func ShortID(id string, n int) string {
	id = strings.TrimSpace(strings.TrimPrefix(id, "sha256:"))
	if n <= 0 || len(id) <= n {
		return id
	}
	return id[:n]
}

func firstLabel(labels map[string]string, keys ...string) string {
	for _, key := range keys {
		if value := strings.TrimSpace(labels[key]); value != "" {
			return value
		}
	}
	return ""
}

func sortedLabelKeys(labels map[string]string) []string {
	keys := make([]string, 0, len(labels))
	for key := range labels {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func containsMCP(s string) bool {
	s = strings.ToLower(s)
	return strings.Contains(s, "mcp") || strings.Contains(s, "modelcontextprotocol")
}
