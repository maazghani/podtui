# podtui

A Catppuccin Mocha terminal inspector for **running Podman containers**.

It is intentionally narrow: no image browser, pod browser, volume browser, or dashboard sprawl. The left pane lists running containers. The right pane shows what matters when you are running MCP server containers:

- command / entrypoint
- compose or MCP labels when present
- published ports
- network names, IPs, and aliases
- mounts, including socket-looking mounts
- CPU, memory, network I/O, block I/O, and PIDs from `podman stats`
- environment variable keys with values hidden

## Run

```sh
go run ./cmd/podtui
```

Use demo data without touching Podman:

```sh
go run ./cmd/podtui --demo
```

Build a binary:

```sh
go build -o bin/podtui ./cmd/podtui
```

## Keys

- `j` / `k`: move selection
- `/`: filter running containers
- `r`: refresh
- `?` / `F1`: help
- `q`: quit

## Font

Terminal apps cannot force the user's font. For the Satoshi look, install Satoshi locally and set it as the font in your terminal profile.
