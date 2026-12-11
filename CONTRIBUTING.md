# Contributing to whatmask

Bug reports, ideas and pull requests are welcome. For anything bigger than a small fix, please open an issue first so we can agree on the approach.

## Building and testing

You need [Go](https://go.dev/doc/install) 1.21 or newer. If the project needs a newer Go than you have, Go downloads it automatically.

```bash
git clone https://github.com/whud/whatmask.git
cd whatmask
go test ./...
go build ./cmd/whatmask/
./whatmask /24
./whatmask --serve      # web interface on http://localhost:8080
```

To build and run the Docker image locally:

```bash
docker build -t whatmask .
docker run --rm -p 8080:8080 whatmask
```

## Project layout

| Path | What it is |
|---|---|
| `cmd/whatmask/main.go` | Command-line mode, web server, JSON API and rate limiting |
| `cmd/whatmask/static/` | The web interface (HTML, CSS, JavaScript), built into the program |
| `internal/whatmask/` | The subnet calculations for IPv4 and IPv6 |
| `Dockerfile` | Builds the Docker image |
| `.github/workflows/docker.yml` | Builds, scans and publishes the Docker image |
| `.github/workflows/release.yml` | Publishes a GitHub Release with downloadable programs |
| `.goreleaser.yaml` | Which programs the release contains |
| `.github/dependabot.yml` | Automatic update pull requests for Go and the workflows |

## Pull requests

- Run `go test ./...` and `gofmt -l .` (it should print nothing) before you push.
- Add a test for any change in how input is read or results are calculated.
- Every pull request is built, tested and scanned for known vulnerabilities automatically.

## Releasing

This section is for maintainers.

Releases are built by GitHub Actions. To publish a new version:

```bash
git tag -a v1.2.3 -m "v1.2.3"
git push origin v1.2.3
```

This publishes:

- the Docker image, tagged `1.2.3`, `1.2`, `1` and `latest`
- a [GitHub Release](https://github.com/whud/whatmask/releases) with downloadable programs for Linux, macOS and Windows, a checksum file and release notes

Use [semantic versioning](https://semver.org): raise the last number for fixes, the middle number for new features, and the first number for changes that break how people use whatmask.

### Keeping releases patched

- **Every Monday** the newest release's Docker image is rebuilt with the newest Go patch release, scanned, and republished under the same tags. If the scan finds a vulnerability that has a fix, nothing is published and GitHub emails you. To run it by hand, open the **Actions** tab, choose **Docker image** and click **Run workflow**.
- **Dependabot** opens pull requests when a new Go version or workflow update is available. After merging one that updates Go, make a new patch release so the downloadable programs and the weekly rebuilds use it.
- **GitHub pauses scheduled workflows** in public repositories after 60 days without commits. It emails you first; turn it back on under the **Actions** tab.
