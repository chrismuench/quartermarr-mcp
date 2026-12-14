FROM golang:1.26.12 AS build
ARG VERSION=dev
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" -o /quartermaster ./src/cmd/quartermaster

FROM gcr.io/distroless/static-debian12:nonroot
ARG VERSION=dev
LABEL org.opencontainers.image.title="Quartermaster" \
      org.opencontainers.image.description="MCP server for Overseerr, Plex, Sonarr and Radarr" \
      org.opencontainers.image.source="https://github.com/chrismuench/quartermaster-mcp" \
      org.opencontainers.image.licenses="MIT" \
      org.opencontainers.image.version="${VERSION}"
COPY --from=build /quartermaster /quartermaster
# HTTP mode by default in the image (Unraid and other detached hosts); needs QUARTERMASTER_AUTH_TOKEN.
# For stdio, run with: docker run -i --rm -e QUARTERMASTER_LISTEN= ...
ENV QUARTERMASTER_LISTEN=:8080
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=5s --retries=3 CMD ["/quartermaster", "healthcheck"]
ENTRYPOINT ["/quartermaster"]
