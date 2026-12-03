# Laravel Go Oh Dear proof

A separate test app for the released `v0.1.0` versions of Spatie's Laravel Health and Schedule Monitor Go packages. It has no custom domain and no public mutation endpoints.

Keep the Cloud app, its database and its Oh Dear monitor running until Freek has reviewed the results.

## Configuration

Use Go 1.27 and a dedicated Postgres database. Set `DATABASE_URL`, `APP_KEY`, `APP_URL` and `APP_ENV=production` through Laravel Cloud.

Set these variables through Cloud, never in the repository:

- `OH_DEAR_API_TOKEN` with access to the test monitor
- `OH_DEAR_MONITOR_ID` with the test monitor's ID
- `OH_DEAR_HEALTH_CHECK_SECRET` matching that monitor's application health secret
- `QUEUE_CONNECTION=sync` so scheduler event listeners deliver pings without a separate worker
- `HEALTH_FRESH_RESULTS=true` so Oh Dear's authenticated polls run the health probes
- `HEALTH_NOTIFICATIONS_ENABLED=false` so Oh Dear owns alert delivery
- `CACHE_STORE=memory` for this single-instance test app

Build with `CGO_ENABLED=0 go build -trimpath -o app .`. Enable Cloud's native scheduler. Run these deploy commands:

```sh
./app migrate --force
./app schedule-monitor:verify
./app schedule-monitor:sync --keep-old
```

Configure Oh Dear to fetch `/oh-dear-health-check-results`. Missing or incorrect health secrets return 403.

## Failure and recovery controls

The `go-proof-success` task completes every minute. The `go-proof-controlled` task normally completes every minute too. Change it through Cloud's command API or Commands tab:

```sh
./app proof:control schedule failed
./app proof:control schedule late
./app proof:control schedule ok
```

`failed` returns an intentional error. `late` skips due runs, so Oh Dear can detect a real missed deadline after the one-minute grace period. `ok` resumes successful check-ins.

Control the health probe separately:

```sh
./app proof:control health failed
./app proof:control health ok
```

Both controls persist in the dedicated database. The health endpoint also checks database connectivity, cache round trips and the production environment.

## Local checks

```sh
go test -race ./...
go vet ./...
go mod tidy -diff
go mod verify
```

The application test uses SQLite and exercises health authentication, controlled health failure and recovery, and persisted controls. It does not prove that Oh Dear received results. That requires the live Cloud app, Oh Dear API state and dashboard evidence.
