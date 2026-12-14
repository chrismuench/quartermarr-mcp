# Releasing

Container images are built by `.github/workflows/release.yml` when a version tag is pushed.

```sh
git tag v0.1.0
git push origin v0.1.0
```

The workflow builds `linux/amd64` and `linux/arm64`, pushes `ghcr.io/chrismuench/quartermaster-mcp` with tags `0.1.0`, `0.1` and `latest`, and creates a GitHub release with generated notes.

## One-time: make the image public

GitHub creates new container packages as private. After the first release, open the repo's **Packages** sidebar, then the `quartermaster-mcp` package, **Package settings**, **Change visibility**, **Public**. Until then Unraid cannot pull it.

## Unraid template

`unraid/quartermaster.xml` is served from the `main` branch. Edit it there when variables change.
