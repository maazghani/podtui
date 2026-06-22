package podman

func DemoSnapshot() Snapshot {
	return Snapshot{
		Demo: true,
		Containers: []Container{
			{
				ID:         "b2c3d4e5f6a1",
				Name:       "github-mcp",
				Image:      "ghcr.io/github/github-mcp-server:latest",
				State:      "running",
				Status:     "Up 1h 8m",
				Ports:      "127.0.0.1:9001->8080/tcp",
				Created:    "1 hour ago",
				RunningFor: "Up 1h 8m",
				Command:    "stdio",
				Entrypoint: "/server/github-mcp-server",
				WorkingDir: "/server",
				PID:        48231,
				Labels: map[string]string{
					"com.docker.compose.project":   "mcp",
					"com.docker.compose.service":   "github",
					"io.modelcontextprotocol.name": "github",
				},
				EnvKeys: []string{"GITHUB_PERSONAL_ACCESS_TOKEN", "MCP_TRANSPORT"},
				Networks: []NetworkAttachment{
					{Name: "podman", IP: "10.88.0.12", Aliases: []string{"github-mcp", "github"}},
				},
				Mounts: []Mount{
					{Type: "bind", Source: "/Users/mghani/.config/github-mcp", Destination: "/config", RW: true},
				},
				Stats: ContainerStats{CPUPercent: 1.4, CPU: "1.4%", MemUsage: "86.3MiB / 7.68GiB", MemPercent: "1.1%", NetIO: "1.2MB / 488kB", BlockIO: "0B / 12.4MB", PIDs: "12"},
			},
			{
				ID:         "c3d4e5f6a1b2",
				Name:       "filesystem-mcp",
				Image:      "ghcr.io/modelcontextprotocol/server-filesystem:latest",
				State:      "running",
				Status:     "Up 5h 33m",
				Ports:      "-",
				Created:    "5 hours ago",
				RunningFor: "Up 5h 33m",
				Command:    "/workspace",
				Entrypoint: "node /app/dist/index.js",
				WorkingDir: "/app",
				PID:        48120,
				Labels: map[string]string{
					"com.docker.compose.project": "mcp",
					"com.docker.compose.service": "filesystem",
				},
				EnvKeys: []string{"MCP_ROOTS", "NODE_ENV"},
				Networks: []NetworkAttachment{
					{Name: "podman", IP: "10.88.0.13", Aliases: []string{"filesystem-mcp", "fs"}},
				},
				Mounts: []Mount{
					{Type: "bind", Source: "/Users/mghani/src", Destination: "/workspace", RW: true},
					{Type: "bind", Source: "/run/user/501/podman/podman.sock", Destination: "/run/podman.sock", RW: false},
				},
				Stats: ContainerStats{CPUPercent: 0.3, CPU: "0.3%", MemUsage: "142.8MiB / 7.68GiB", MemPercent: "1.8%", NetIO: "820kB / 701kB", BlockIO: "4.1MB / 6.8MB", PIDs: "21"},
			},
			{
				ID:         "d4e5f6a1b2c3",
				Name:       "postgres",
				Image:      "postgres:15-alpine",
				State:      "running",
				Status:     "Up 5h 33m",
				Ports:      "127.0.0.1:5432->5432/tcp",
				Created:    "5 hours ago",
				RunningFor: "Up 5h 33m",
				Command:    "postgres",
				WorkingDir: "/var/lib/postgresql/data",
				PID:        47788,
				Labels: map[string]string{
					"com.docker.compose.project": "mcp",
					"com.docker.compose.service": "postgres",
				},
				EnvKeys: []string{"POSTGRES_DB", "POSTGRES_USER", "POSTGRES_PASSWORD"},
				Networks: []NetworkAttachment{
					{Name: "podman", IP: "10.88.0.10", Aliases: []string{"postgres", "db"}},
				},
				Mounts: []Mount{
					{Type: "volume", Name: "pgdata", Source: "pgdata", Destination: "/var/lib/postgresql/data", RW: true},
				},
				Stats: ContainerStats{CPUPercent: 2.1, CPU: "2.1%", MemUsage: "248.0MiB / 7.68GiB", MemPercent: "3.1%", NetIO: "3.8MB / 2.2MB", BlockIO: "81MB / 129MB", PIDs: "8"},
			},
		},
		System: System{
			Connection: "local",
			OS:         "Linux",
			Kernel:     "6.8.9-arch1-1",
			Arch:       "arm64",
			Version:    "5.1.0",
			CPUs:       8,
		},
	}
}
