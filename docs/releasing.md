# Releasing

Container images are built by `.github/workflows/release.yml` when a version tag is pushed.

```sh
git tag v0.1.0
git push origin v0.1.0
```

The workflow builds `linux/amd64` and `linux/arm64`, pushes `ghcr.io/chrismuench/quartermarr-mcp` with tags `0.1.0`, `0.1` and `latest`, and creates a GitHub release with generated notes.

## One-time: make the image public

GitHub creates new container packages as private. After the first release, open the repo's **Packages** sidebar, then the `quartermarr-mcp` package, **Package settings**, **Change visibility**, **Public**. Until then Unraid cannot pull it.

## Unraid template

The template lives in [chrismuench/unraid-templates](https://github.com/chrismuench/unraid-templates) (`templates/quartermarr.xml`), which Community Applications reads. Edit it there when variables change, and list new settings in [Unraid](unraid.md#updating): existing containers keep their old copy of the template.
