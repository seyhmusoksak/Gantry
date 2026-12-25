<img src="assets/icon.svg" width="72" height="72" alt="">

# Gantry

Gantry is a desktop application for operating [Talos Linux](https://www.talos.dev) clusters on macOS and Linux. It talks directly to the Talos and Kubernetes APIs and brings monitoring, troubleshooting, etcd maintenance, backups and upgrades into one window.

![Cluster overview](docs/images/overview.webp)

It ships as a single application. `talosctl`, `kubectl` and other command line tools are not required, and no agent is installed on the cluster.

## Contents

- [Features](#features)
- [Screenshots](#screenshots)
- [Installation](#installation)
- [Getting started](#getting-started)
- [How upgrades work](#how-upgrades-work)
- [Data and security](#data-and-security)
- [Building from source](#building-from-source)
- [Development](#development)

## Features

**Clusters**
- Manage several clusters side by side. A connection is opened only when you select Connect and is closed when you select Disconnect.
- Health, versions, node metrics, etcd status and failing pods on one page.
- Live events and logs from one node or from the whole cluster.

**Nodes**
- CPU, memory, network and storage metrics, services and their logs, reboot and shutdown.
- Containers and images: logs, restart, pod deletion, image pull, removal and cleanup of unused images.
- Processes, network interfaces, connections, disks and a file browser.
- Packet capture with interface or pod selection, tcpdump filters, a live packet list and `.pcap` export.
- A browser for every Talos resource, with live lists and YAML.
- Machine configuration editor with validation by Talos, a diff before applying and a backup of the previous version.
- Proxy settings.

**Terminal**
- Shells in containers, debug containers for images without a shell, and a root shell on the node.
- The Talos dashboard for one node or the whole cluster.
- Sessions stay open in tabs while you move between pages.

**etcd and backups**
- Members, quorum, database size, leadership transfer, defragmentation and quota alarm recovery.
- Removal of lost members and re-creation of a returning control plane node.
- Verified etcd backups and full cluster recovery from a backup. An interrupted recovery can be resumed.

**Upgrades**
- Guided Talos and Kubernetes upgrades with preflight checks, an automatic etcd backup, health checks between nodes and a live log for each stage.

**Kubernetes access**
- Open the selected cluster in Freelens, k9s or a `kubectl` terminal, or copy a kubeconfig path. Only installed tools are listed.

**Search**
- Press `Cmd+K` on macOS or `Ctrl+K` on Linux to open any cluster, node or page. Familiar commands such as `tcpdump`, `lsblk`, `dmesg` or `crictl ps` lead to the matching screen.

## Screenshots

| Node status | Containers and shells |
| --- | --- |
| ![Node status with metrics and services](docs/images/node.webp) | ![Container list with the shell selector](docs/images/containers.webp) |

| Upgrades | Talos dashboard |
| --- | --- |
| ![Available Talos and Kubernetes upgrades](docs/images/upgrades.webp) | ![Talos dashboard in the built-in terminal](docs/images/talos-dashboard.webp) |

| Search | Light theme |
| --- | --- |
| ![Search by command name](docs/images/command-palette.webp) | ![Container list in the light theme](docs/images/light-theme.webp) |

## Installation

### Requirements

| | Supported |
| --- | --- |
| macOS | 12 or later, Apple silicon or Intel |
| Linux | A distribution with GTK 4 and WebKitGTK 6.0, such as Debian 13, Ubuntu 24.04 or Fedora 45, and later |
| Talos | Upgrades from within Gantry require Talos v1.14 or later |

### Download

Every [release](https://github.com/seyhmusoksak/Gantry/releases/latest) contains packages for macOS and Linux, together with their SHA-256 checksums.

| System | Package |
| --- | --- |
| macOS, Apple silicon and Intel | [gantry-macos-universal.zip](https://github.com/seyhmusoksak/Gantry/releases/latest/download/gantry-macos-universal.zip) |
| Debian and Ubuntu, x86-64 | [gantry-linux-amd64.deb](https://github.com/seyhmusoksak/Gantry/releases/latest/download/gantry-linux-amd64.deb) |
| Debian and Ubuntu, ARM64 | [gantry-linux-arm64.deb](https://github.com/seyhmusoksak/Gantry/releases/latest/download/gantry-linux-arm64.deb) |
| Fedora, x86-64 | [gantry-linux-amd64.rpm](https://github.com/seyhmusoksak/Gantry/releases/latest/download/gantry-linux-amd64.rpm) |
| Fedora, ARM64 | [gantry-linux-arm64.rpm](https://github.com/seyhmusoksak/Gantry/releases/latest/download/gantry-linux-arm64.rpm) |

**macOS.** Extract the archive and move `Gantry.app` to the Applications folder. The application is signed ad hoc and is not notarized by Apple, so macOS blocks it the first time. Open it once, then select Open Anyway under System Settings, Privacy & Security.

**Linux.** Install the package from the directory you downloaded it to:

```sh
sudo apt install ./gantry-linux-amd64.deb   # Debian, Ubuntu
sudo dnf install ./gantry-linux-amd64.rpm   # Fedora
```

### Optional tools

| Tool | Used for |
| --- | --- |
| `tcpdump` | Reading packet captures. Included in macOS and recommended by the Linux packages. |
| Freelens, k9s, `kubectl` | Opening a cluster in another application |

## Getting started

1. Start Gantry and add a cluster. Select the default `~/.talos/config` or another talosconfig file.
2. Select Connect. Gantry finds the nodes of the cluster and obtains the Kubernetes credentials through the Talos API.
3. Select a node to see its containers, processes, network, disks and configuration.

The talosconfig needs the `os:admin` role for operations that change the cluster. The computer must be able to reach port 50000 on the control plane nodes and the Kubernetes API address of the cluster.

## How upgrades work

1. Gantry checks node, etcd and Kubernetes health and shows the upgrade order. Nothing changes until you start the upgrade.
2. An etcd backup is created and verified.
3. For Talos, nodes are upgraded one at a time, workers first. Each node must be healthy before the next one starts. For Kubernetes, the control plane components are updated first and the kubelets after them, without rebooting nodes.
4. If a step fails, the upgrade stops at that node and the remaining nodes are not changed.

Gantry keeps the computer awake during an upgrade. Keep the application open until the upgrade is complete.

## Data and security

Gantry has no server component and sends no telemetry. Apart from your clusters, it contacts only `factory.talos.dev` and `dl.k8s.io` to look up available versions.

| | macOS | Linux |
| --- | --- | --- |
| Application data | `~/Library/Application Support/Gantry` | `~/.config/gantry` |
| Exported kubeconfig files | `~/.kube/talos-*.yaml` | `~/.kube/talos-*.yaml` |

- Credentials are stored in `secrets/` with permissions that restrict them to your user account, like `~/.talos/config`. They are not encrypted. Use full disk encryption such as FileVault or LUKS.
- Backups are stored in `backups/` with the same permissions. They contain the secrets of the cluster and are never deleted automatically.
- Secret values in Talos resources stay hidden until you ask for them.

Set `GANTRY_DATA_DIR` to keep all data, including exported kubeconfig files, in another directory. This is useful for testing.

## Building from source

The build needs [Go](https://go.dev/dl/) 1.27 or later, [Node.js](https://nodejs.org) 22 or later and the Wails command line tool:

```sh
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.2.0
export PATH="$PATH:$(go env GOPATH)/bin"
```

**macOS.** Install the Xcode command line tools with `xcode-select --install`, then build the application:

```sh
wails3 task package                    # bin/Gantry.app for this Mac
wails3 task darwin:package:universal   # bin/Gantry.app for Apple silicon and Intel
```

**Linux.** Install the build dependencies, then build `bin/gantry.deb` and `bin/gantry.rpm`:

```sh
sudo apt install build-essential pkg-config libgtk-4-dev libwebkitgtk-6.0-dev
wails3 task package
```

**Linux packages from any system.** With Docker, no build dependencies are needed. The packages match the architecture of the Docker host; set `DOCKER_DEFAULT_PLATFORM=linux/amd64` or `linux/arm64` to select another one.

```sh
wails3 task package:linux
```

## Development

```sh
wails3 task dev       # run with live reload
wails3 task test      # run every check
wails3 task package   # build the package for this system
```

Gantry is written in Go with [Wails](https://wails.io) and in TypeScript with React. The Go code follows a hexagonal architecture: use cases depend on interfaces, and adapters implement them.

```
main.go                      connects the adapters to the core
internal/domain              rules and types, standard library only
internal/ports               interfaces the core expects from the outside
internal/app                 use cases
internal/adapters/inbound    services exposed to the user interface
internal/adapters/outbound   Talos, Kubernetes, storage, packet capture, system integration
frontend/src/features        user interface, one directory per feature
build                        packaging for macOS and Linux
```

`internal/architecture_test.go` enforces the boundaries between the layers.

The tests above need no cluster. Read-only tests against a real cluster run when its configuration is provided:

```sh
TALOS_TEST_CONFIG=/path/to/talosconfig KUBE_TEST_CONFIG=/path/to/kubeconfig \
  go test -run TestLive -v ./internal/...
```

Every push to `main` and every pull request is tested and packaged on macOS and Linux. A version tag such as `v0.2.0` publishes a release with these packages.

When you update the Talos dependency, copy the `replace` directives in `go.mod` from the `go.mod` file of that Talos release.
