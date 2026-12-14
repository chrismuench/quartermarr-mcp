FROM golang:1.26.12 AS build
ARG VERSION=dev
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" -o /quartermarr ./src/cmd/quartermarr

FROM gcr.io/distroless/static-debian12:nonroot
ARG VERSION=dev
LABEL org.opencontainers.image.title="Quartermarr" \
      org.opencontainers.image.description="MCP server for Overseerr, Plex, Sonarr and Radarr" \
      org.opencontainers.image.source="https://github.com/chrismuench/quartermarr-mcp" \
      org.opencontainers.image.licenses="MIT" \
      org.opencontainers.image.version="${VERSION}"
COPY --from=build /quartermarr /quartermarr
# HTTP mode by default in the image (Unraid and other detached hosts); needs QUARTERMARR_AUTH_TOKEN.
# For stdio, run with: docker run -i --rm -e QUARTERMARR_LISTEN= ...
ENV QUARTERMARR_LISTEN=:8080
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=5s --retries=3 CMD ["/quartermarr", "healthcheck"]
ENTRYPOINT ["/quartermarr"]
