# Technitium Simple UI

This simple frontend is convenient in situations where Technitium is deployed in
a shared or family setting as an ad blocker. The default Technitium UI is dense
and confusing when most users will only be interested in temporarily disabling
the ad blocking.

This service is stateless and lightweight, it is easy to deploy and use.

<img src="docs/img/screenshot.png" width="550">

## Quickstart

See the example [docker-compose.yml](examples/docker-compose.yml) file.

## Configuration

| Env Var             | Description                                           |
|---------------------|-------------------------------------------------------|
| TECHNITIUM_BASE_URL | URL base for the Technitum API                        |
| TECHNITIUM_TOKEN    | Technitium API token, made in main UI under user menu |

Other options are available, see the [config.go](internal/config/config.go) file.

## Local Development

```shell
# run locally
make run

# build the binary
make build
```

UI loads at `http://localhost:8080`

Swagger doc is available at `http://localhost:8080/swagger/index.html`