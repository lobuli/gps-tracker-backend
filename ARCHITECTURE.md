# GPS Tracker Architecture

This is a practical architecture for ESP32 + GNSS devices that can send updates over LoRaWAN or cellular, with mobile app live tracking.

```mermaid
flowchart LR
  A[ESP32 + GNSS] --> B{Transport Manager}
  B -->|LoRaWAN small packets| C[LoRaWAN Gateway]
  C --> D[LoRaWAN Network Server\nTTN or ChirpStack]
  D --> E[Ingestion Adapter\nMQTT or Webhook Consumer]

  B -->|Cellular HTTPS or MQTT| F[Direct Ingestion API]

  E --> G[Backend Ingestion Service]
  F --> G

  G --> H[Dedup + Validation + Normalization]
  H --> I[(Hot DB: PostgreSQL + PostGIS)]
  H --> R[(Redis)]
  H --> J[(Cold Store: S3 or Blob + Parquet)]

  I --> K[Realtime Fanout\nWebSocket or SSE]
  R --> K
  I --> L[REST Query API]
  R --> N[Alerts and Geofence Engine]

  K --> M[Mobile App]
  L --> M
  I --> N[Alerts and Geofence Engine]
  N --> O[Push Notifications]
  O --> M
```

## Device-side Design

- Use a transport manager with failover policy.
- Recommended policy: LoRaWAN for compact heartbeat updates, cellular for richer payloads and backfill.
- Store unsent GPS points in local flash as a ring buffer.
- Include these core fields in every record: `device_id`, `message_id`, `timestamp_utc`, `lat`, `lon`, `source`.
- On reconnect, upload buffered points oldest-first using the bulk API.
- Keep LoRaWAN payloads compact using binary encoding (CBOR/protobuf/custom packed format).
- Use JSON for cellular payloads during early development for easier debugging.

## Network Path

- LoRaWAN path: device -> gateway -> network server -> MQTT/webhook adapter -> ingestion service.
- Cellular path: device -> HTTPS/MQTT -> ingestion service.
- Both paths should converge into the same dedupe/validation pipeline.

## Backend Services

- Ingestion API for single and bulk location writes.
- Validation and normalization layer.
- Idempotent dedupe by `message_id` (fallback fingerprint if missing).
- Hot storage for latest position and history queries.
- Redis for pub/sub fanout, short-lived cache, and queue-ready alert pipelines.
- Realtime stream service for live map updates.
- Alerts engine for geofence, inactivity, low battery, and overspeed events.

## Mobile Integration

- Use WebSocket/SSE for live map movement.
- Use REST for history playback and time-ranged queries.
- Use push notifications for alert events.
- Use server timestamps for ordering tracks.

## Minimal Data Model

- `devices`: id, metadata, firmware, owner.
- `location_events`: device_id, message_id, timestamp_utc, geom, speed, heading, battery, source, received_at.
- `device_latest`: one record per device for quick latest-position reads.
- `alerts`: device_id, type, state, occurred_at, payload.

## Security and Reliability

- Authenticate devices with per-device API keys or mTLS on cellular ingest.
- Authenticate LoRaWAN network-server integration to backend.
- Keep globally unique `message_id` values per device for idempotency.
- Add metrics for ingest latency, duplicate rate, and dropped/invalid payloads.

## Rollout Strategy

- Phase 1: single service + PostgreSQL + WebSocket + mobile POC.
- Phase 2: add Redis and worker queue for alerts and push delivery.
- Phase 3: split ingestion/query/alerts into separate services only if scale requires it.
