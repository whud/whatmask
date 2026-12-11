<h1 align="center">whatmask</h1>

<p align="center">
  Go rewrite of whatmask: single-binary IPv4 and IPv6 subnet calculator for the command line, with an optional web interface and JSON API.
</p>

<p align="center">
  <a href="https://github.com/whud/whatmask/releases/latest"><img src="https://img.shields.io/github/v/release/whud/whatmask" alt="Latest release"></a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/whud/whatmask" alt="License: GPL-3.0"></a>
</p>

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

<p align="center">
  <img src="docs/screenshot.png" alt="The whatmask web interface showing the details of 192.168.1.0/24" width="480">
</p>

## Features

- **Mask formats:** `/24`, `255.255.255.0`, `0xffffff00` and wildcard (`0.0.0.255`)
- **IPv6:** compressed and expanded notation, address type (Global Unicast, Link-Local, Unique Local, …)
- **Command line:** single binary for Linux, macOS and Windows, no dependencies
- **Web interface** with live results and a **JSON API:** from the same binary (`whatmask --serve`) or as a 3MB Docker image
- **x86-64 and ARM64** on every platform

## Quick start

### Command line

Requires [Go](https://go.dev/doc/install) 1.21 or newer:

```bash
go install github.com/whud/whatmask/cmd/whatmask@latest
whatmask /24
```

<details>
<summary><b>Adding Go's bin folder to PATH</b></summary>
<br>

`go install` places the binary in `~/go/bin` (`%USERPROFILE%\go\bin` on Windows). If that folder is not on your `PATH`, add it:

| Shell | Command |
|---|---|
| zsh (macOS default) | `echo 'export PATH="$PATH:$HOME/go/bin"' >> ~/.zshrc && source ~/.zshrc` |
| bash (Linux default) | `echo 'export PATH="$PATH:$HOME/go/bin"' >> ~/.bashrc && source ~/.bashrc` |
| fish | `fish_add_path ~/go/bin` |
| Windows | Set by the Go installer. Open a new terminal. |

`echo $SHELL` shows your current shell.

</details>

<details>
<summary><b>Updating and uninstalling</b></summary>
<br>

Check the version with `whatmask --version`. Update by running `go install` again. Uninstall by deleting `~/go/bin/whatmask` (`%USERPROFILE%\go\bin\whatmask.exe` on Windows).

</details>

Without Go: download a prebuilt binary for Linux, macOS or Windows from the [latest release](https://github.com/whud/whatmask/releases/latest).

<details>
<summary><b>Using a downloaded binary</b></summary>
<br>

Unpack it and run it from that folder:

```
./whatmask /24            # Linux and macOS
.\whatmask.exe /24        # Windows (PowerShell)
```

To run `whatmask` from any folder, move it to a folder on your `PATH`. On macOS, if the system says the developer cannot be verified, run `xattr -d com.apple.quarantine whatmask` first.

</details>

### Web interface

Requires [Docker](https://docs.docker.com/get-docker/). Runs on x86-64 and ARM64:

```bash
docker run -d --name whatmask --restart unless-stopped -p 8080:8080 ghcr.io/whud/whatmask
```

The interface is served on <http://localhost:8080>.

## Usage

```bash
whatmask /24                  # mask
whatmask 192.168.1.0/24       # IPv4 network
whatmask 2001:db8::1/48       # IPv6 network
```

| Input | Examples | Output |
|---|---|---|
| IPv4 mask | `/24` `255.255.255.0` `0xffffff00` `0.0.0.255` | Mask in all notations, usable host count |
| IPv4 network | `192.168.1.0/24` `10.0.0.1/255.0.0.0` | Mask details, network, broadcast, usable range |
| IPv6 network | `2001:db8::1/48` `fe80::1/10` `::1/128` | Network, last address, address count, address type |

Input containing a colon is parsed as IPv6. `whatmask --help` lists all options.

## Web server

`whatmask --serve` starts the web server on port 8080. Set another port with `--port` or the `PORT` environment variable.

Requests are limited to 60 per minute per client. The server also provides a [JSON API](docs/api.md):

```bash
curl "localhost:8080/api/calc?input=192.168.1.0/24"
```

<details>
<summary><b>Behind a Cloudflare Tunnel</b></summary>
<br>

When the server is reachable only through Cloudflare, bind the port to `127.0.0.1` and pass `--trust-cloudflare`:

```bash
docker run -d --name whatmask --restart unless-stopped -p 127.0.0.1:8080:8080 ghcr.io/whud/whatmask --trust-cloudflare
```

This rate-limits by the client address in Cloudflare's `Cf-Connecting-Ip` header. Without it, all tunnel traffic shares one limit. Do not use it on a directly reachable server: the header can be forged to bypass the limit.

</details>

<details>
<summary><b>Updating and image tags</b></summary>
<br>

Pull the new image and recreate the container with the same options:

```bash
docker pull ghcr.io/whud/whatmask
docker stop whatmask && docker rm whatmask
docker run -d --name whatmask --restart unless-stopped -p 8080:8080 ghcr.io/whud/whatmask
```

| Tag | Contents |
|---|---|
| `latest` | Newest release, rebuilt weekly with current Go security fixes and scanned for known vulnerabilities |
| `1` | Newest 1.x release, no breaking changes |
| `1.2.0` | That exact release as built; not rebuilt |
| `main` | Development version, for testing only |

`--restart unless-stopped` restarts the container after a crash or reboot. `-p 3000:8080` serves on port 3000. To build the image locally: `docker build -t whatmask .`

</details>

## More

- [JSON API reference](docs/api.md)
- [Contributing](CONTRIBUTING.md): building from source, tests, releases

## History

whatmask was written in C by Joe Laffey of Laffey Computer Imaging and released under the GPL ([original page](http://www.laffeycomputer.com/whatmask.html); last version 1.2, 2003).

Mike Gee ([@geezyx](https://github.com/geezyx)) later rewrote it in Ruby: [geezyx/whatmask](https://github.com/geezyx/whatmask). This project started from his repository and is a new implementation in Go with IPv6 support.

The web interface and JSON API were added because a command-line tool is not convenient in every situation where you need a subnet calculator.

Built with [Claude Code](https://claude.com/claude-code) by Anthropic.

## License

[GPL-3.0-or-later](LICENSE)
