# CI/CD Workflows

This project uses GitHub Actions workflows under `.github/workflows`.

## `ci.yml`
Runs on:
- `pull_request`
- `push` to `main` (excluding tags)
- manual trigger (`workflow_dispatch`)

Jobs:
- `test`: runs `make test`
- `build`: runs `make build VERSION_TAG=ci` and uploads `dist/technitium-proxy` artifact
- `docs`: runs `make docs` and fails if generated Swagger files are not committed
- `docker-image`: builds Docker image locally in CI (`technitium-proxy:ci`)

## `release.yml`
Runs on:
- push of tags matching `v*.*.*`

Purpose:
- drafts a GitHub release using `release-drafter`
- uses the tag as release version

Config file:
- `.github/release-drafter.yml`

## `publish.yml`
Runs on:
- GitHub release published event

Purpose:
- builds and publishes multi-arch Docker images to GHCR:
  - `linux/amd64`
  - `linux/arm64`
- pushes by digest, then creates and pushes a manifest list
- tags are derived from release semver via `docker/metadata-action`

Image:
- `ghcr.io/<owner>/<repo>`

Build args:
- `VERSION_TAG` is set from `github.event.release.tag_name`

## Notes
- Swagger docs are generated into `internal/swaggerdocs` via `make docs`.
- Docker build requires generated Swagger docs to exist because server imports that package.
