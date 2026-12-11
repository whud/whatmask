# whatmask

A subnet calculator for IPv4 and IPv6. Give it a mask or a network and it tells you everything about it:

```
$ whatmask 192.168.1.0/24
Address:          192.168.1.0
CIDR:             /24
Netmask:          255.255.255.0
Hex:              0xffffff00
Wildcard:         0.0.0.255
Network:          192.168.1.0
Broadcast:        192.168.1.255
First usable:     192.168.1.1
Last usable:      192.168.1.254
Usable hosts:     254
```

It runs in your terminal, or as a small web server with a browser UI and a JSON API.

**Features:**
- Accepts masks in any common format: `/24`, `255.255.255.0`, `0xffffff00` or a wildcard (`0.0.0.255`)
- IPv6 support with compressed and expanded notation
- IPv6 address type classification (Global Unicast, Link-Local, Unique Local, etc.)
- Web UI with live results as you type
- JSON REST API for programmatic use
- Single binary with no dependencies, plus a 2.5MB Docker image

## Install

There are three ways to get whatmask:

- **Download a ready-made program** (below): no other software needed.
- **Install with Go**: if you already have Go, see [Install with Go](#install-with-go).
- **Run the web interface with Docker**: see [Running with Docker](#running-with-docker).

### Download a ready-made program

Go to the [latest release](https://github.com/whud/whatmask/releases/latest) and download the file for your system:

| System | File |
|---|---|
| Linux (most PCs and servers) | `whatmask_*_linux_amd64.tar.gz` |
| Linux on ARM (e.g. Raspberry Pi 4/5) | `whatmask_*_linux_arm64.tar.gz` |
| macOS with Apple chip (M1 and later) | `whatmask_*_darwin_arm64.tar.gz` |
| macOS with Intel chip | `whatmask_*_darwin_amd64.tar.gz` |
| Windows | `whatmask_*_windows_amd64.zip` |

Unpack it and move the `whatmask` program somewhere on your `PATH`. On Linux and macOS, for example:

```bash
tar xzf whatmask_*_linux_amd64.tar.gz
sudo mv whatmask /usr/local/bin/
whatmask /24
```

On macOS, if you downloaded with a browser, macOS may block the program the first time. Allow it under System Settings → Privacy & Security, or remove the download flag with `xattr -d com.apple.quarantine whatmask`.

To update, download the latest release again. `checksums.txt` on the release page lets you verify the download with `sha256sum --check --ignore-missing checksums.txt`.

### Install with Go

**Prerequisite:** [Go](https://go.dev/doc/install) 1.21 or newer. Run `go version` to check. If your Go is older than the version whatmask needs, Go downloads the right version automatically.

#### 1. Install whatmask

```bash
go install github.com/whud/whatmask/cmd/whatmask@latest
```

This downloads whatmask, builds it, and saves the program in Go's `bin` folder, which is `~/go/bin` on macOS and Linux or `%USERPROFILE%\go\bin` on Windows.

#### 2. Make sure `whatmask` runs

Try it:

```bash
whatmask /24
```

If you see subnet output, you're done. 🎉

If you get `command not found` (or `'whatmask' is not recognized` on Windows), your terminal doesn't know about Go's `bin` folder yet. Add it to your `PATH` using the commands for your shell:

**macOS (zsh, the default):**

```bash
echo 'export PATH="$PATH:$HOME/go/bin"' >> ~/.zshrc
source ~/.zshrc
```

**Linux (bash, the default):**

```bash
echo 'export PATH="$PATH:$HOME/go/bin"' >> ~/.bashrc
source ~/.bashrc
```

**fish:**

```fish
fish_add_path ~/go/bin
```

**Windows:** the Go installer normally sets this up for you, so open a new terminal window and try again.

Not sure which shell you use? Run `echo $SHELL`.

Then run `whatmask /24` again.

#### Updating and uninstalling

Run `whatmask --version` to see which version you have. To update, run the install command again. To uninstall, delete the binary with `rm ~/go/bin/whatmask`, or delete `%USERPROFILE%\go\bin\whatmask.exe` on Windows.

## Usage

Pass a subnet mask or network as an argument:

```bash
whatmask /24                  # what does a /24 mask look like?
whatmask 255.255.255.0        # same, from a dotted netmask
whatmask 0xffffff00           # same, from hex
whatmask 192.168.1.0/24       # full details for a network
whatmask 10.0.0.1/255.0.0.0   # network with a dotted netmask
whatmask 2001:db8::1/48       # IPv6 network
```

A mask on its own (like `/24`) gives the mask details and host count. A mask with an address (like `192.168.1.0/24`) also gives the network, broadcast and usable address range.

### Supported inputs

- **IPv4 mask:** `/24`, `255.255.255.0`, `0xffffff00`, or `0.0.0.255` (wildcard)
- **IPv4 network:** `192.168.1.0/24`, `10.0.0.1/255.255.255.0`
- **IPv6 network:** `2001:db8::1/48`, `fe80::1/10`, `::1/128`

IPv4 and IPv6 are auto-detected — if the input contains a colon, it's treated as IPv6.

Run `whatmask --help` for a summary.

## Web interface

whatmask can also run as a web server, which gives you a browser UI with live results as you type:

```bash
whatmask --serve               # http://localhost:8080
whatmask --serve --port 3000   # http://localhost:3000
```

The port can also be set with the `PORT` environment variable. The default is `8080`.

### Running with Docker

To host the web interface without installing Go, run the prebuilt image (works on x86-64 and ARM64):

```bash
docker run -d --name whatmask --restart unless-stopped -p 8080:8080 ghcr.io/whud/whatmask
```

`--restart unless-stopped` makes Docker start the container again after a crash or reboot, unless you stop it yourself. To use a different port, change the first number: `-p 3000:8080` serves on port 3000.

`ghcr.io/whud/whatmask` means the `latest` tag: the newest release. The newest release is rebuilt every week with the latest Go security fixes and scanned for known vulnerabilities before it is published, so pulling `latest` regularly keeps you patched. Other tags:

- `1`: the newest 1.x release, which never includes breaking changes
- `1.1.0` (any exact version): that release, as it was built at the time; not rebuilt with later security fixes
- `main`: the current development version, for testing only

To update to the latest image:

```bash
docker pull ghcr.io/whud/whatmask
docker stop whatmask && docker rm whatmask
docker run -d --name whatmask --restart unless-stopped -p 8080:8080 ghcr.io/whud/whatmask
```

To build the image yourself instead, run `docker build -t whatmask .` from a clone of this repo.

### JSON API

While the server is running, you can also query it from scripts:

```bash
curl "localhost:8080/api/calc?input=/24"
curl "localhost:8080/api/calc?input=192.168.1.0/24"
curl "localhost:8080/api/calc?input=2001:db8::1/48"
```

#### `GET /api/calc?input=<value>`

**IPv4 mask-only** (e.g. `?input=/24`):

```json
{
  "mode": "mask",
  "cidr": 24,
  "netmask": "255.255.255.0",
  "hex": "0xffffff00",
  "wildcard": "0.0.0.255",
  "usable": 254
}
```

**IPv4 network** (e.g. `?input=192.168.1.100/24`):

```json
{
  "mode": "network",
  "address": "192.168.1.100",
  "cidr": 24,
  "netmask": "255.255.255.0",
  "hex": "0xffffff00",
  "wildcard": "0.0.0.255",
  "network": "192.168.1.0",
  "broadcast": "192.168.1.255",
  "first": "192.168.1.1",
  "last": "192.168.1.254",
  "usable": 254
}
```

**IPv6 network** (e.g. `?input=2001:db8::1/48`):

```json
{
  "mode": "network6",
  "address": "2001:db8::1",
  "address_full": "2001:0db8:0000:0000:0000:0000:0000:0001",
  "cidr": 48,
  "network": "2001:db8::",
  "network_full": "2001:0db8:0000:0000:0000:0000:0000:0000",
  "last": "2001:db8:0:ffff:ffff:ffff:ffff:ffff",
  "last_full": "2001:0db8:0000:ffff:ffff:ffff:ffff:ffff",
  "total": "1208925819614629174706176",
  "type": "Global Unicast"
}
```

**Error** (400):

```json
{
  "error": "invalid input"
}
```

#### `GET /api/version`

Returns the running version, for example `{"version": "v1.2.0"}`.

## Development

```bash
git clone https://github.com/whud/whatmask.git
cd whatmask
go test ./...
go build ./cmd/whatmask/
./whatmask /24
```

### Releasing

Releases are built by GitHub Actions. To publish a new version:

```bash
git tag v1.2.3
git push origin v1.2.3
```

This publishes the Docker image (`1.2.3`, `1.2`, `1`, `latest`) and a [GitHub Release](https://github.com/whud/whatmask/releases) with the downloadable programs and release notes. Use [semantic versioning](https://semver.org): raise the last number for fixes, the middle number for new features, and the first number for changes that break how people use whatmask.

Make a new release after merging a Dependabot pull request that updates Go, so the downloadable programs and the weekly Docker rebuilds use the new Go version.

## History

This is a complete rewrite of the original [whatmask](http://www.laffeycomputer.com/whatmask.html) C command-line tool by Joe Laffey. 

The [Ruby rewrite](https://github.com/geezyx/whatmask) by Mike Gee served as the starting point. This version is a single Go binary that works both as a command-line tool and as a web service.

This project was built with [Claude Code](https://claude.ai/claude-code) by Anthropic.

## License

GPL-3.0
