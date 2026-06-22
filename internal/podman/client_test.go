package podman

import "testing"

func TestParseContainersKeepsRunningShape(t *testing.T) {
	input := []byte(`[
		{
			"Id": "a1b2c3d4e5f6",
			"Names": ["web"],
			"Image": "nginx:alpine",
			"State": "running",
			"Status": "Up 2 hours",
			"Ports": [{"host_ip":"0.0.0.0","host_port":8080,"container_port":80,"protocol":"tcp"}],
			"Created": "2 hours ago"
		}
	]`)
	containers := parseContainers(input)
	if len(containers) != 1 {
		t.Fatalf("len(containers) = %d, want 1", len(containers))
	}
	if containers[0].Name != "web" {
		t.Fatalf("Name = %q, want web", containers[0].Name)
	}
	if containers[0].Ports != "0.0.0.0:8080->80/tcp" {
		t.Fatalf("Ports = %q", containers[0].Ports)
	}
	if !containers[0].IsRunning() {
		t.Fatalf("container should be running")
	}
}

func TestMergeInspectAddsMCPUsageClues(t *testing.T) {
	containers := []Container{{ID: "a1b2c3d4e5f6", Name: "github-mcp", Image: "old", State: "running"}}
	inspect := []byte(`[
		{
			"Id": "a1b2c3d4e5f6",
			"Name": "/github-mcp",
			"Config": {
				"Image": "ghcr.io/github/github-mcp-server:latest",
				"Entrypoint": ["/server"],
				"Cmd": ["stdio"],
				"Env": ["MCP_TRANSPORT=stdio", "TOKEN=secret"],
				"Labels": {
					"com.docker.compose.project": "mcp",
					"com.docker.compose.service": "github"
				}
			},
			"State": {"Status": "running", "Pid": 123, "StartedAt": "today"},
			"NetworkSettings": {
				"Ports": {"8080/tcp": [{"HostIp": "127.0.0.1", "HostPort": "9001"}]},
				"Networks": {"podman": {"IPAddress": "10.88.0.2", "Aliases": ["github"]}}
			},
			"Mounts": [{"Type": "bind", "Source": "/tmp/podman.sock", "Destination": "/sock", "RW": false}]
		}
	]`)

	got := mergeInspect(containers, inspect)[0]
	if got.Image != "ghcr.io/github/github-mcp-server:latest" {
		t.Fatalf("Image = %q", got.Image)
	}
	if got.DisplayCommand() != "/server stdio" {
		t.Fatalf("DisplayCommand = %q", got.DisplayCommand())
	}
	if got.Ports != "127.0.0.1:9001->8080/tcp" {
		t.Fatalf("Ports = %q", got.Ports)
	}
	if len(got.UsageClues()) < 3 {
		t.Fatalf("expected MCP usage clues, got %#v", got.UsageClues())
	}
}
