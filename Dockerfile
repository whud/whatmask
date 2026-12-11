# Build stage: runs on the build machine's own architecture and cross-compiles
# for the target, so multi-architecture images build fast without emulation.
FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS build
ARG TARGETOS TARGETARCH
# Version shown by whatmask --version; set by the release workflow.
ARG VERSION=
WORKDIR /src
# go.sum* also copies go.sum once the project has dependencies.
COPY go.mod go.sum* ./
COPY cmd/ cmd/
COPY internal/ internal/
RUN go test ./...
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o /whatmask ./cmd/whatmask/

FROM scratch
COPY --from=build /whatmask /whatmask
USER 65534:65534
EXPOSE 8080
ENTRYPOINT ["/whatmask", "--serve"]
