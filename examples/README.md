# Example Docker Compose Deployment

## 1) Configure environment

```bash
cd examples
cp .env.example .env
```

Edit `.env` and set at least:
- `TECHNITIUM_BASE_URL`
- `TECHNITIUM_TOKEN`

## 2) Set image

Update `image:` in `docker-compose.yml` to your published image tag.

Example:
- `ghcr.io/my-org/lc-technitium-simple-ui:v0.0.1`

## 3) Start

```bash
docker compose up -d
```

## 4) Verify

```bash
curl http://localhost:8080/healthz
```

UI:
- `http://localhost:8080/`

Swagger UI:
- `http://localhost:8080/swagger/index.html`
