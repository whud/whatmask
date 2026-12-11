# Contributing

Bug reports, feature requests and pull requests are welcome. Open an issue before starting larger changes.

## Build and test

Requires [Go](https://go.dev/doc/install) 1.21 or newer. A newer toolchain required by `go.mod` is downloaded automatically.

```bash
git clone https://github.com/whud/whatmask.git
cd whatmask
go test ./...
go build ./cmd/whatmask/
./whatmask /24
./whatmask --serve      # web interface on http://localhost:8080
```

Docker image:

```bash
docker build -t whatmask .
docker run --rm -p 8080:8080 whatmask
```

## Project layout

| Path | Contents |
|---|---|
| `cmd/whatmask/main.go` | CLI, web server, JSON API, rate limiting |
| `cmd/whatmask/static/` | Web interface (HTML, CSS, JavaScript), embedded in the binary |
| `internal/whatmask/` | IPv4 and IPv6 subnet calculations |
| `Dockerfile` | Docker image build |
| `.github/workflows/docker.yml` | Builds, scans and publishes the Docker image |
| `.github/workflows/release.yml` | Publishes GitHub Releases with prebuilt binaries |
| `.goreleaser.yaml` | Release binary configuration |
| `.github/dependabot.yml` | Update pull requests for the Go base image, workflow actions and Go modules |

## Pull requests

- Run `go test ./...` and `gofmt -l .` before pushing. `gofmt -l .` must print nothing.
- Changes to input parsing or calculations require a test.
- Pull requests are built, tested and scanned for known vulnerabilities automatically.

## Releasing

Maintainers only. Releases are built by GitHub Actions from a version tag:

```bash
git tag -a v1.2.3 -m "v1.2.3"
git push origin v1.2.3
```

A release publishes:

- the Docker image, tagged `1.2.3`, `1.2`, `1` and `latest`
- a [GitHub Release](https://github.com/whud/whatmask/releases) with binaries for Linux, macOS and Windows, checksums and release notes

Versions follow [semantic versioning](https://semver.org): patch for fixes, minor for new features, major for breaking changes.

### Security updates

- **Weekly rebuild:** every Monday the newest release's Docker image is rebuilt with the latest Go patch release, scanned and republished under the same tags. If the scan finds a vulnerability with an available fix, nothing is published and GitHub emails a failed-run notice. Manual run: **Actions** → **Docker image** → **Run workflow**.
- **Dependabot** opens pull requests for new Go base images, workflow actions and Go modules. After merging a Go update, publish a patch release so the binaries and weekly rebuilds use it.
- **Scheduled workflows pause** in public repositories after 60 days without activity. GitHub sends a warning email first. Re-enable under **Actions**.
