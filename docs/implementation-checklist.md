# Technitium Proxy Service Implementation Checklist

Status: in-review
Owner: shared
Last updated: 2026-03-19

## 1. Scope and constraints
- [x] Backend uses Gin.
- [x] Frontend is pure HTML5 (no external libraries).
- [x] UI never calls Technitium directly.
- [x] Service is stateless (no DB).
- [x] Backend exposes REST API for UI actions and status queries.

## 2. Internal API contract (frontend -> this service)
- [x] Define `GET /api/status`.
- [x] Define `POST /api/blocking/disable`.
- [x] Define `POST /api/blocking/restore`.
- [x] Define standard JSON error envelope.
- [x] Define validation errors and status codes.
- [x] Generate OpenAPI docs from Gin handlers/routes.
- [x] Review and approve generated API contract with product/UX expectations.

### OpenAPI tooling candidates
- `swaggo/swag` + `swaggo/gin-swagger`: best fit for Gin route annotations and hosted Swagger UI.
- `go-swagger`: stronger CLI/codegen ecosystem, but less direct Gin-first workflow.

### Proposed response envelope
```json
{
  "ok": true,
  "data": {},
  "error": null
}
```

### Internal endpoint mapping (decided)
- `GET /api/status`
  - Calls Technitium: `POST /api/settings/get` with `token` in the form body
  - Returns normalized status fields:
    - `blocking_enabled` (from `response.enableBlocking`)
    - `temporary_disable_till` (from `response.temporaryDisableBlockingTill`, if present)
    - `blocking_type` (from `response.blockingType`)
    - `block_list_count` (derived from `response.blockListUrls` length)
- `POST /api/blocking/disable`
  - Input: `{ "minutes": <int> }`
  - Calls Technitium: `POST /api/settings/temporaryDisableBlocking` with `token`, `minutes`
  - Returns normalized status payload with `temporary_disable_till`
- `POST /api/blocking/restore`
  - Input: empty body
  - Calls Technitium: `POST /api/settings/temporaryDisableBlocking` with `token`, `minutes=0`
  - Returns normalized status payload

## 3. Upstream contract (this service -> Technitium)
- [x] Document base URL and auth method.
- [x] Document status endpoint mapping.
- [x] Document disable endpoint mapping.
- [x] Document restore endpoint mapping.
- [ ] Document timeout/retry behavior.
- [x] Document error mapping from upstream to internal API.

### Known upstream details from `api docs.txt`
- Base URL: `https://technitium.svc.skyline.family`
- Auth: token passed as query or form parameter `token`
- Status endpoint:
  - `GET /api/settings/get?token=...`
  - Permission: `Settings: View`
- Disable endpoint:
  - `POST /api/settings/temporaryDisableBlocking` with form fields:
    - `token`
    - `minutes` (integer)
  - Permission: `Settings: Modify`
  - Response includes `response.temporaryDisableBlockingTill`
- Restore endpoint:
  - No dedicated restore API documented in file
  - Confirmed behavior: call `temporaryDisableBlocking` with `minutes=0` to end temporary disable

## 4. Disable duration UX/validation
- [x] Backend-configurable preset durations.
- [x] Freeform duration input.
- [x] Server-side min/max bounds.
- [x] Input normalization (integer + unit handling).
- [x] Decide payload format (minutes vs seconds).

### Current settings
- Presets (minutes): `1, 5, 10, 60`
- Min custom: `1`
- Max custom: `1440`
- Upstream unit: `minutes`

## 5. UI behavior
- [x] Status panel shows current blocking state.
- [x] Disable controls include presets and custom duration.
- [x] Restore control is explicit and immediate.
- [x] Result messages are clear for success/failure.
- [x] Accessibility basics (labels, button text, focus order). *(accepted risk for internal-only use)*

## 6. Auto-refresh strategy (no DOM thrashing)
- [x] Poll `GET /api/status` on interval.
- [x] Update only changed fields (simple diff before write).
- [x] Skip updates while submit is in-flight.
- [x] Handle transient errors without full UI reset.
- [x] Confirm refresh interval target.

### Current behavior
- Poll interval: `10s`
- Backoff on failures: `10s -> 20s -> 30s (cap)`

## 7. Security and operations
- [x] Keep Technitium credentials server-side only.
- [x] Load configuration from environment variables (standard library).
- [x] CSRF strategy for POST routes: cross-origin browser requests are rejected.
- [x] Request timeout and context cancellation.
- [x] Use `sirupsen/logrus` for structured logging.
- [ ] Structured logs include request ID + upstream latency.
- [x] Add health endpoint (`GET /healthz`).

## 8. Testing checklist
- [x] Unit tests for Technitium client with mocked upstream.
- [x] Handler tests for request validation and status codes.
- [ ] Manual test: disable with preset.
- [ ] Manual test: disable with custom duration.
- [ ] Manual test: restore blocking.
- [ ] Manual test: upstream auth failure.
- [ ] Manual test: upstream timeout/unavailable.

## 9. Build and release
- [x] Add tooling to compile a binary.
- [x] Support build-time version injection via ldflags.
- [x] Add multi-stage Dockerfile for minimal deployment image.
- [x] Add CI artifact build step.

### Build commands
- `make build` (default version: `dev`)
- `make build VERSION_TAG=v0.0.1`

## 10. Open questions
- [x] Confirm exact Technitium API endpoints and payloads.
- [x] Confirm duration unit expected by Technitium.
- [x] Confirm if `minutes=0` is the correct restore behavior upstream.
- [ ] Confirm if restore and disable are idempotent upstream.
- [ ] Confirm if self-signed certs are in play.
- [ ] Confirm final status fields for UI display.

## 11. Technitium API intake
Filled from `docs/api docs.txt` and user-provided environment details.

### Base
- Base URL: `https://technitium.svc.skyline.family`
- Auth type: API token
- Auth field/location: `token` query/form parameter
- TLS/self-signed constraints: not yet confirmed

### Status endpoint
- Method + path: `GET /api/settings/get`
- Query/body params: `token`
- Example success response:
  - `status = ok`
  - `response.enableBlocking = true|false`
  - `response.temporaryDisableBlockingTill = <timestamp>` (when temporarily disabled)
- Example error response:
  - `status = invalid-token` or `status = error` with `errorMessage`

### Disable endpoint
- Method + path: `POST /api/settings/temporaryDisableBlocking`
- Duration unit: `minutes`
- Request payload: `token`, `minutes` form fields
- Example success response:
  - `status = ok`
  - `response.temporaryDisableBlockingTill = <timestamp>`
- Behavior if already disabled: not yet confirmed

### Restore endpoint
- Method + path: no dedicated endpoint documented
- Request payload: `POST /api/settings/temporaryDisableBlocking` with `minutes=0`
- Example success response:
  - `status = ok`
  - `response.temporaryDisableBlockingTill` is set to current/past timestamp
  - follow-up `GET /api/settings/get` returns `enableBlocking = true` and no `temporaryDisableBlockingTill`
- Behavior if already enabled: expected no-op (to verify explicitly)

### Operational behavior
- Rate limits: not documented
- Timeout expectations: not documented
- Idempotency notes: not documented
