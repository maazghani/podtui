package podman

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"sort"
	"strconv"
	"strings"
	"time"
)

type Client struct {
	Bin     string
	Timeout time.Duration
}

func NewClient(bin string) Client {
	if strings.TrimSpace(bin) == "" {
		bin = "podman"
	}
	return Client{Bin: bin, Timeout: 6 * time.Second}
}

func (c Client) Load(ctx context.Context) (Snapshot, error) {
	ps, err := c.run(ctx, "ps", "--format", "json")
	if err != nil {
		snapshot := DemoSnapshot()
		snapshot.Demo = true
		snapshot.Warnings = append(snapshot.Warnings, err.Error())
		return snapshot, err
	}

	snapshot := Snapshot{
		Containers: onlyRunning(parseContainers(ps)),
		System:     System{Connection: "local"},
	}

	if len(snapshot.Containers) > 0 {
		args := []string{"inspect"}
		for _, container := range snapshot.Containers {
			args = append(args, container.ID)
		}
		if out, err := c.run(ctx, args...); err == nil {
			snapshot.Containers = mergeInspect(snapshot.Containers, out)
		} else {
			snapshot.Warnings = append(snapshot.Warnings, err.Error())
		}

		if out, err := c.run(ctx, "stats", "--no-stream", "--format", "json"); err == nil {
			snapshot.Containers = mergeStats(snapshot.Containers, out)
		} else {
			snapshot.Warnings = append(snapshot.Warnings, err.Error())
		}
	}

	if out, err := c.run(ctx, "info", "--format", "json"); err == nil {
		snapshot.System = parseInfo(out)
		snapshot.System.Connection = "local"
	} else {
		snapshot.Warnings = append(snapshot.Warnings, err.Error())
	}

	return snapshot, nil
}

func (c Client) run(ctx context.Context, args ...string) ([]byte, error) {
	timeout := c.Timeout
	if timeout <= 0 {
		timeout = 6 * time.Second
	}
	cmdCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	cmd := exec.CommandContext(cmdCtx, c.Bin, args...)
	out, err := cmd.CombinedOutput()
	if cmdCtx.Err() == context.DeadlineExceeded {
		return out, fmt.Errorf("%s %s timed out", c.Bin, strings.Join(args, " "))
	}
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if msg == "" {
			msg = err.Error()
		}
		return out, fmt.Errorf("%s %s: %s", c.Bin, strings.Join(args, " "), msg)
	}
	return out, nil
}

func parseContainers(out []byte) []Container {
	var items []map[string]any
	if !decodeJSON(out, &items) {
		return nil
	}
	containers := make([]Container, 0, len(items))
	for _, item := range items {
		name := stringField(item, "Name", "Names")
		if names := stringSliceField(item, "Names"); len(names) > 0 {
			name = names[0]
		}
		status := stringField(item, "Status")
		state := stringField(item, "State")
		if state == "" {
			state = status
		}
		runningFor := status
		if strings.HasPrefix(strings.ToLower(runningFor), "up ") {
			runningFor = "Up " + strings.TrimSpace(runningFor[3:])
		}
		containers = append(containers, Container{
			ID:         stringField(item, "ID", "Id", "ContainerID"),
			Name:       strings.TrimPrefix(name, "/"),
			Image:      stringField(item, "Image", "ImageName"),
			State:      normalizeState(state, status),
			Status:     status,
			Ports:      formatPorts(mapValue(item, "Ports")),
			Created:    stringField(item, "Created", "CreatedAt"),
			RunningFor: runningFor,
		})
	}
	return containers
}

func onlyRunning(containers []Container) []Container {
	running := make([]Container, 0, len(containers))
	for _, container := range containers {
		if container.IsRunning() {
			running = append(running, container)
		}
	}
	return running
}

func mergeInspect(containers []Container, out []byte) []Container {
	var records []map[string]any
	if !decodeJSON(out, &records) {
		return containers
	}
	byID := map[string]map[string]any{}
	byName := map[string]map[string]any{}
	for _, record := range records {
		id := stringField(record, "ID", "Id")
		name := strings.TrimPrefix(stringField(record, "Name"), "/")
		if id != "" {
			byID[id] = record
			byID[ShortID(id, 12)] = record
		}
		if name != "" {
			byName[name] = record
		}
	}
	for index, container := range containers {
		record := byID[container.ID]
		if record == nil {
			record = byID[container.ShortID(12)]
		}
		if record == nil {
			record = byName[container.Name]
		}
		if record == nil {
			continue
		}
		containers[index] = applyInspect(container, record)
	}
	return containers
}

func applyInspect(container Container, record map[string]any) Container {
	if id := stringField(record, "ID", "Id"); id != "" {
		container.ID = id
	}
	if name := strings.TrimPrefix(stringField(record, "Name"), "/"); name != "" {
		container.Name = name
	}
	if image := firstNonEmpty(
		stringPath(record, "Config", "Image"),
		stringField(record, "ImageName"),
		container.Image,
	); image != "" {
		container.Image = image
	}
	container.State = firstNonEmpty(stringPath(record, "State", "Status"), container.State)
	container.CreatedAt = firstNonEmpty(stringField(record, "Created"), container.CreatedAt)
	container.StartedAt = firstNonEmpty(stringPath(record, "State", "StartedAt"), container.StartedAt)
	container.PID = int(numberPath(record, "State", "Pid"))
	container.WorkingDir = stringPath(record, "Config", "WorkingDir")
	container.Entrypoint = strings.Join(commandParts(pathValue(record, "Config", "Entrypoint")), " ")
	container.Command = strings.Join(commandParts(pathValue(record, "Config", "Cmd")), " ")
	if container.Command == "" {
		container.Command = stringField(record, "Path", "Args")
	}
	container.Labels = parseStringMap(pathValue(record, "Config", "Labels"))
	container.EnvKeys = parseEnvKeys(pathValue(record, "Config", "Env"))
	container.Networks = parseNetworkAttachments(pathValue(record, "NetworkSettings", "Networks"))
	container.Mounts = parseMounts(pathValue(record, "Mounts"))
	if ports := formatPortMap(pathValue(record, "NetworkSettings", "Ports")); ports != "" {
		container.Ports = ports
	}
	return container
}

func mergeStats(containers []Container, out []byte) []Container {
	stats := parseContainerStats(out)
	for index, container := range containers {
		if stat, ok := lookupStats(stats, container); ok {
			containers[index].Stats = stat
		}
	}
	return containers
}

func lookupStats(stats map[string]ContainerStats, container Container) (ContainerStats, bool) {
	keys := []string{
		container.ID,
		container.ShortID(12),
		container.ShortID(8),
		container.Name,
		strings.TrimPrefix(container.Name, "/"),
	}
	for _, key := range keys {
		if stat, ok := stats[key]; ok {
			return stat, true
		}
	}
	return ContainerStats{}, false
}

func parseContainerStats(out []byte) map[string]ContainerStats {
	records := decodeJSONRecords(out)
	stats := map[string]ContainerStats{}
	for _, record := range records {
		stat := ContainerStats{
			CPU:        firstNonEmpty(stringField(record, "CPU", "CPUPerc", "CPU %"), ""),
			CPUPercent: parsePercent(stringField(record, "CPU", "CPUPerc", "CPU %")),
			MemUsage:   stringField(record, "MemUsage", "Mem Usage", "MemUsage/Limit", "Mem"),
			MemPercent: stringField(record, "MemPerc", "Mem %", "MemPercent"),
			NetIO:      stringField(record, "NetIO", "Net IO", "Network"),
			BlockIO:    stringField(record, "BlockIO", "Block IO", "BlockInput/Output"),
			PIDs:       stringField(record, "PIDs", "Pids", "PIDS"),
		}
		for _, key := range []string{
			stringField(record, "ID", "Id", "ContainerID"),
			ShortID(stringField(record, "ID", "Id", "ContainerID"), 12),
			ShortID(stringField(record, "ID", "Id", "ContainerID"), 8),
			strings.TrimPrefix(stringField(record, "Name", "Container"), "/"),
		} {
			if strings.TrimSpace(key) != "" {
				stats[key] = stat
			}
		}
	}
	return stats
}

func parseInfo(out []byte) System {
	var root map[string]any
	if !decodeJSON(out, &root) {
		return System{Connection: "local"}
	}
	version := stringPath(root, "version", "Version")
	if version == "" {
		version = stringPath(root, "Version", "Version")
	}
	osName := stringPath(root, "host", "os")
	if distro := stringPath(root, "host", "distribution", "distribution"); distro != "" {
		osName = distro
	}
	return System{
		Connection: "local",
		OS:         osName,
		Kernel:     stringPath(root, "host", "kernel"),
		Arch:       stringPath(root, "host", "arch"),
		Version:    version,
		CPUs:       int(numberPath(root, "host", "cpus")),
	}
}

func decodeJSON(out []byte, target any) bool {
	out = bytes.TrimSpace(out)
	if len(out) == 0 {
		return false
	}
	decoder := json.NewDecoder(bytes.NewReader(out))
	decoder.UseNumber()
	return decoder.Decode(target) == nil
}

func decodeJSONRecords(out []byte) []map[string]any {
	out = bytes.TrimSpace(out)
	if len(out) == 0 {
		return nil
	}
	var list []map[string]any
	if out[0] == '[' && decodeJSON(out, &list) {
		return list
	}
	lines := splitLines(out)
	for _, line := range lines {
		var item map[string]any
		if decodeJSON([]byte(line), &item) {
			list = append(list, item)
		}
	}
	return list
}

func stringField(item map[string]any, keys ...string) string {
	for _, key := range keys {
		if value := mapValue(item, key); value != nil {
			if s := asString(value); s != "" {
				return s
			}
			if parts := stringSlice(value); len(parts) > 0 {
				return parts[0]
			}
		}
	}
	return ""
}

func stringSliceField(item map[string]any, keys ...string) []string {
	for _, key := range keys {
		if value := mapValue(item, key); value != nil {
			if parts := stringSlice(value); len(parts) > 0 {
				return parts
			}
		}
	}
	return nil
}

func stringPath(root map[string]any, path ...string) string {
	value := pathValue(root, path...)
	return asString(value)
}

func numberPath(root map[string]any, path ...string) float64 {
	return asFloat(pathValue(root, path...))
}

func pathValue(root map[string]any, path ...string) any {
	var current any = root
	for _, key := range path {
		m, ok := current.(map[string]any)
		if !ok {
			return nil
		}
		current = mapValue(m, key)
		if current == nil {
			return nil
		}
	}
	return current
}

func mapValue(item map[string]any, key string) any {
	if item == nil {
		return nil
	}
	if value, ok := item[key]; ok {
		return value
	}
	for itemKey, value := range item {
		if strings.EqualFold(itemKey, key) {
			return value
		}
	}
	return nil
}

func asString(value any) string {
	switch v := value.(type) {
	case nil:
		return ""
	case string:
		return strings.TrimSpace(v)
	case json.Number:
		return v.String()
	case float64:
		if v == float64(int64(v)) {
			return strconv.FormatInt(int64(v), 10)
		}
		return strconv.FormatFloat(v, 'f', 2, 64)
	case bool:
		return strconv.FormatBool(v)
	default:
		return strings.TrimSpace(fmt.Sprint(v))
	}
}

func asFloat(value any) float64 {
	switch v := value.(type) {
	case nil:
		return 0
	case json.Number:
		f, _ := v.Float64()
		return f
	case float64:
		return v
	case int:
		return float64(v)
	case int64:
		return float64(v)
	case string:
		f, _ := strconv.ParseFloat(strings.TrimSpace(strings.TrimSuffix(v, "%")), 64)
		return f
	default:
		return 0
	}
}

func asBool(value any) bool {
	switch v := value.(type) {
	case bool:
		return v
	case string:
		b, _ := strconv.ParseBool(v)
		return b
	default:
		return false
	}
}

func stringSlice(value any) []string {
	switch v := value.(type) {
	case nil:
		return nil
	case []string:
		return v
	case []any:
		out := make([]string, 0, len(v))
		for _, item := range v {
			if s := asString(item); s != "" {
				out = append(out, s)
			}
		}
		return out
	case string:
		if strings.TrimSpace(v) == "" {
			return nil
		}
		return []string{strings.TrimSpace(v)}
	default:
		return nil
	}
}

func normalizeState(state, status string) string {
	state = strings.ToLower(strings.TrimSpace(state))
	status = strings.ToLower(strings.TrimSpace(status))
	switch {
	case strings.Contains(state, "running"), strings.HasPrefix(status, "up "):
		return "running"
	case strings.Contains(state, "exited"), strings.Contains(status, "exited"):
		return "exited"
	case strings.Contains(state, "paused"):
		return "paused"
	case strings.Contains(state, "created"):
		return "created"
	case strings.Contains(state, "stopped"):
		return "stopped"
	default:
		if state != "" {
			return state
		}
		return status
	}
}

func formatPorts(value any) string {
	if s := asString(value); s != "" && !strings.HasPrefix(s, "[") && !strings.HasPrefix(s, "map[") {
		return s
	}
	ports, ok := value.([]any)
	if !ok || len(ports) == 0 {
		return "-"
	}
	parts := make([]string, 0, len(ports))
	for _, raw := range ports {
		item, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		hostIP := firstNonEmpty(stringField(item, "host_ip", "HostIP", "HostIp"), "0.0.0.0")
		hostPort := stringField(item, "host_port", "HostPort")
		containerPort := stringField(item, "container_port", "ContainerPort")
		protocol := firstNonEmpty(stringField(item, "protocol", "Protocol"), "tcp")
		if containerPort == "" {
			continue
		}
		if hostPort == "" {
			parts = append(parts, containerPort+"/"+protocol)
			continue
		}
		parts = append(parts, hostIP+":"+hostPort+"->"+containerPort+"/"+protocol)
	}
	if len(parts) == 0 {
		return "-"
	}
	return strings.Join(parts, ", ")
}

func formatPortMap(value any) string {
	ports, ok := value.(map[string]any)
	if !ok || len(ports) == 0 {
		return ""
	}
	keys := make([]string, 0, len(ports))
	for key := range ports {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, containerPort := range keys {
		raw := ports[containerPort]
		bindings, ok := raw.([]any)
		if !ok || len(bindings) == 0 {
			parts = append(parts, containerPort)
			continue
		}
		for _, bindingRaw := range bindings {
			binding, ok := bindingRaw.(map[string]any)
			if !ok {
				continue
			}
			hostIP := firstNonEmpty(stringField(binding, "HostIp", "HostIP", "host_ip"), "0.0.0.0")
			hostPort := stringField(binding, "HostPort", "host_port")
			if hostPort == "" {
				parts = append(parts, containerPort)
				continue
			}
			parts = append(parts, hostIP+":"+hostPort+"->"+containerPort)
		}
	}
	if len(parts) == 0 {
		return ""
	}
	return strings.Join(parts, ", ")
}

func parseStringMap(value any) map[string]string {
	raw, ok := value.(map[string]any)
	if !ok || len(raw) == 0 {
		return nil
	}
	out := map[string]string{}
	for key, value := range raw {
		out[key] = asString(value)
	}
	return out
}

func parseEnvKeys(value any) []string {
	env := stringSlice(value)
	keys := make([]string, 0, len(env))
	seen := map[string]bool{}
	for _, item := range env {
		key := item
		if before, _, ok := strings.Cut(item, "="); ok {
			key = before
		}
		key = strings.TrimSpace(key)
		if key == "" || seen[key] {
			continue
		}
		seen[key] = true
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func parseNetworkAttachments(value any) []NetworkAttachment {
	raw, ok := value.(map[string]any)
	if !ok || len(raw) == 0 {
		return nil
	}
	names := make([]string, 0, len(raw))
	for name := range raw {
		names = append(names, name)
	}
	sort.Strings(names)
	networks := make([]NetworkAttachment, 0, len(names))
	for _, name := range names {
		item, ok := raw[name].(map[string]any)
		if !ok {
			continue
		}
		networks = append(networks, NetworkAttachment{
			Name:      name,
			IP:        stringField(item, "IPAddress", "IP"),
			Gateway:   stringField(item, "Gateway"),
			Aliases:   stringSlice(mapValue(item, "Aliases")),
			Mac:       stringField(item, "MacAddress"),
			NetworkID: stringField(item, "NetworkID"),
		})
	}
	return networks
}

func parseMounts(value any) []Mount {
	raw, ok := value.([]any)
	if !ok || len(raw) == 0 {
		return nil
	}
	mounts := make([]Mount, 0, len(raw))
	for _, mountRaw := range raw {
		item, ok := mountRaw.(map[string]any)
		if !ok {
			continue
		}
		mounts = append(mounts, Mount{
			Type:        stringField(item, "Type"),
			Name:        stringField(item, "Name"),
			Source:      firstNonEmpty(stringField(item, "Source"), stringField(item, "Name")),
			Destination: stringField(item, "Destination"),
			Mode:        stringField(item, "Mode"),
			RW:          asBool(mapValue(item, "RW")),
		})
	}
	return mounts
}

func commandParts(value any) []string {
	parts := stringSlice(value)
	clean := parts[:0]
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" && part != "<nil>" {
			clean = append(clean, part)
		}
	}
	return clean
}

func splitLines(out []byte) []string {
	raw := strings.Split(strings.ReplaceAll(string(out), "\r\n", "\n"), "\n")
	lines := make([]string, 0, len(raw))
	for _, line := range raw {
		line = strings.TrimRight(line, "\r")
		if strings.TrimSpace(line) != "" {
			lines = append(lines, line)
		}
	}
	return lines
}

func parsePercent(s string) float64 {
	s = strings.TrimSpace(strings.TrimSuffix(s, "%"))
	value, _ := strconv.ParseFloat(s, 64)
	return value
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value != "" {
			return value
		}
	}
	return ""
}
