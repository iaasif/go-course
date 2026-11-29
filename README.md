# Events API

A Gin CRUD API that writes structured logs to stdout and `logs/app.log`, and
exports them to SigNoz using OpenTelemetry OTLP over HTTP.

## Run

Start SigNoz with its OTLP HTTP receiver available at `localhost:4318`, then
start the API:

```sh
go run .
```

The API listens on port `8081`. Logs are written to `logs/app.log` in JSON
format. Each request is logged with its method, path, route, status, duration,
and client IP. The service name shown in SigNoz is `events-api`; exported
OpenTelemetry logs include both severity and a `level` attribute.

## Configuration

| Variable | Default | Description |
| --- | --- | --- |
| `LOG_FILE` | `logs/app.log` | Local log file path |
| `OTEL_SERVICE_NAME` | `events-api` | Service name attached to exported logs |
| `OTEL_EXPORTER_OTLP_ENDPOINT` | `http://localhost:4318` | OTLP HTTP endpoint |
| `OTEL_EXPORTER_OTLP_LOGS_ENDPOINT` | — | Optional logs-specific OTLP endpoint |
| `OTEL_EXPORTER_OTLP_HEADERS` | — | Optional OTLP request headers, such as a SigNoz Cloud ingestion key |

When using `OTEL_EXPORTER_OTLP_LOGS_ENDPOINT`, provide the complete logs URL,
including `/v1/logs`. Set the endpoint and any required headers according to
your SigNoz deployment. The API also keeps writing to the local file if SigNoz
is temporarily unavailable.

For local SigNoz, use HTTP (not HTTPS) and ensure the collector is running:

```sh
unset OTEL_EXPORTER_OTLP_LOGS_ENDPOINT
export OTEL_EXPORTER_OTLP_ENDPOINT=http://localhost:4318
```

OpenTelemetry export errors are written locally at most once per minute; the
log includes a count of suppressed repeats.
