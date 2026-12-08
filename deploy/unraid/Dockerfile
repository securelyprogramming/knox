FROM golang:1.26.8-alpine@sha256:8ac98ca534ac3f51e1f420a1dd2c15e74c75cfa0f23f3ad27eb5d7236c349a0c AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
RUN go test ./... \
 && CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o /out/knox-server ./cmd/knox-server \
 && CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o /out/knox ./cmd/knox \
 && GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o /out/knox-darwin-arm64 ./cmd/knox
FROM scratch
COPY --from=build /out/knox-server /knox-server
COPY --from=build /out/knox /knox
COPY --from=build /out/knox-darwin-arm64 /knox-darwin-arm64
USER 10001:10001
EXPOSE 9443
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
  CMD ["/knox-server", "healthcheck"]
ENTRYPOINT ["/knox-server"]
