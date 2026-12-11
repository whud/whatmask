FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY cmd/ cmd/
COPY internal/ internal/
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /whatmask ./cmd/whatmask/

FROM scratch
COPY --from=build /whatmask /whatmask
USER 65534:65534
EXPOSE 8080
ENTRYPOINT ["/whatmask", "--serve"]
