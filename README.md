# GPS Tracker Backend (Go)

This service ingests GPS locations from your ESP32 tracker over either LoRaWAN or cellular, and supports store-and-forward bulk uploads when the device reconnects.

## Features

- Single location ingest endpoint for real-time updates
- Bulk ingest endpoint for buffered offline updates
- De-duplication by `message_id` (or content fingerprint fallback)
- Latest location lookup by device
- Historical lookup with time filtering and limits

## Run

```powershell
go run .
```

Default port is `8080`.

Use a custom port:

```powershell
$env:PORT="9090"; go run .
```

## Run With Docker Compose

Start the full local stack (API + PostGIS + Redis):

```powershell
docker compose up --build
```

Run in detached mode:

```powershell
docker compose up --build -d
```

Stop services:

```powershell
docker compose down
```

Stop and remove volumes:

```powershell
docker compose down -v
```

Service endpoints:

- API: http://localhost:8080
- PostGIS/PostgreSQL: localhost:5432
- Redis: localhost:6379

Notes:

- `DATABASE_URL` and `REDIS_ADDR` are provided to the API container in `docker-compose.yml`.
- The current API implementation is in-memory. PostGIS and Redis are included now to match the target architecture and make the next persistence step straightforward.

## API

### Health

`GET /healthz`

### Real-time single location

`POST /v1/locations`

Example:

```json
{
  "message_id": "esp32-abc-0001",
  "device_id": "esp32-abc",
  "timestamp": "2026-06-28T11:15:00Z",
  "latitude": 40.7412,
  "longitude": -73.9896,
  "source": "cellular",
  "buffered": false,
  "meta": {
    "battery_v": 3.87,
    "rssi": -95
  }
}
```

### Buffered bulk upload (when network returns)

`POST /v1/locations/bulk`

Example:

```json
{
  "updates": [
    {
      "message_id": "esp32-abc-1001",
      "device_id": "esp32-abc",
      "timestamp": "2026-06-28T10:00:00Z",
      "latitude": 40.7400,
      "longitude": -73.9900,
      "source": "lorawan",
      "buffered": true
    },
    {
      "message_id": "esp32-abc-1002",
      "device_id": "esp32-abc",
      "timestamp": "2026-06-28T10:05:00Z",
      "latitude": 40.7405,
      "longitude": -73.9897,
      "source": "lorawan",
      "buffered": true
    }
  ]
}
```

### Latest location by device

`GET /v1/devices/{device_id}/latest`

### Device history

`GET /v1/devices/{device_id}/history?from=2026-06-28T00:00:00Z&to=2026-06-29T00:00:00Z&limit=500`

- `from` and `to` are optional RFC3339 timestamps
- `limit` is optional (default `200`, max `5000`)

### Realtime WebSocket stream

`GET /v1/ws/locations`

Optional query filter:

- `device_id` to receive updates only for one device

Examples:

- All devices: `ws://localhost:8080/v1/ws/locations`
- Single device: `ws://localhost:8080/v1/ws/locations?device_id=esp32-abc`

Event payload:

```json
{
  "type": "location_update",
  "device_id": "esp32-abc",
  "data": {
    "device_id": "esp32-abc",
    "timestamp": "2026-06-28T11:15:00Z",
    "latitude": 40.7412,
    "longitude": -73.9896,
    "source": "cellular",
    "received_at": "2026-06-28T11:15:02Z",
    "fingerprint": "mid:esp32-abc-0001"
  }
}
```

## Notes for ESP32

- Set `message_id` on every sent location; this prevents duplicates if retries happen.
- Send `source` as `lorawan` or `cellular`.
- For offline buffering, mark `buffered=true` during reconnect upload.
- Keep device timestamps in UTC RFC3339 format.

## Architecture

Architecture details and Mermaid diagram are documented in [ARCHITECTURE.md](ARCHITECTURE.md).
