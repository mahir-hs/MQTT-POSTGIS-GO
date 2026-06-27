# GPS Tracker Backend

A high-performance GPS tracking platform backend built in Go, designed to handle 1,000+ connected devices sending location updates every 10 seconds.

## Architecture

- **Backend**: Go with Chi web framework
- **Database**: PostgreSQL + TimescaleDB (time-series data)
- **Cache**: Redis (live location caching)
- **Device Communication**: MQTT (publish/subscribe)
- **Real-time Updates**: WebSocket

## Project Structure

```
gps-tracker-backend/
├── cmd/server/           # Application entry point
├── internal/
│   ├── api/              # HTTP handlers & WebSocket
│   ├── cache/            # Redis cache implementation
│   ├── config/           # Configuration management
│   ├── database/         # PostgreSQL operations
│   ├── models/           # Data structures
│   ├── protocol/         # MQTT handler
│   └── service/          # Business logic
├── migrations/           # Database schema
├── docker-compose.yml    # Local development stack
└── go.mod / go.sum       # Dependencies
```

## Getting Started

### Prerequisites
- Go 1.21+
- Docker & Docker Compose (for local development)

### Setup Local Development

1. **Clone and setup dependencies**
   ```bash
   cd gps-tracker-backend
   go mod tidy
   ```

2. **Start services (PostgreSQL, Redis, MQTT)**
   ```bash
   docker-compose up -d
   ```

3. **Copy environment file**
   ```bash
   cp .env.example .env
   ```

4. **Run migrations**
   ```bash
   # Connect to postgres and run migrations
   psql -h localhost -U postgres -d gps_tracker -f migrations/001_initial_schema.sql
   ```

5. **Start the server**
   ```bash
   go run ./cmd/server
   ```

Server will start on:
- HTTP API: `http://localhost:8080`
- WebSocket: `ws://localhost:8081`

## API Endpoints

### Health Check
```
GET /health
```

### Location Operations
```
POST /api/v1/locations                          # Submit GPS location
GET /api/v1/devices/{deviceID}/location/latest # Get latest location
GET /api/v1/devices/{deviceID}/locations       # Get location history
GET /api/v1/locations/live                     # Get all live locations
```

## MQTT Device Communication

Devices publish GPS data to:
```
Topic: devices/{IMEI}/location
Payload: {
  "latitude": 23.8103,
  "longitude": 90.4125,
  "altitude": 5.0,
  "speed": 45.5,
  "heading": 180.0,
  "accuracy": 10.0,
  "timestamp": 1718817600000
}
```

## WebSocket Real-Time Updates

Connect to `ws://localhost:8081` to receive live location updates.

Subscribe to a device:
```json
{"device_id": "device-uuid"}
```

Receive updates:
```json
{
  "device_id": "device-uuid",
  "latitude": 23.8103,
  "longitude": 90.4125,
  "altitude": 5.0,
  "speed": 45.5,
  "heading": 180.0,
  "timestamp": "2024-06-20T12:00:00Z",
  "updated_at": "2024-06-20T12:00:00Z"
}
```

## Database Schema

### Devices Table
- `id`: UUID (primary key)
- `imei`: String (unique device identifier)
- `name`: String
- `status`: Enum (active, inactive, offline)
- `created_at`, `updated_at`: Timestamps

### Locations Table (TimescaleDB Hypertable)
- `id`: UUID
- `device_id`: Foreign key to devices
- `latitude`, `longitude`: Coordinates
- `altitude`, `speed`, `heading`: Movement data
- `accuracy`: GPS accuracy in meters
- `timestamp`: When device recorded the location
- `received_at`: When backend received it

## Next Steps

1. **Implement TODO items** in the codebase:
   - Complete database query implementations
   - Implement IMEI extraction from MQTT topics
   - Add authentication/authorization
   - Implement geofence logic
   - Add alerting system

2. **Testing**
   - Unit tests for service layer
   - Integration tests with test database
   - Load testing with 1000+ devices

3. **Deployment**
   - Set up cloud infrastructure (AWS/GCP/Azure)
   - Configure production database with proper backups
   - Setup monitoring and logging (Prometheus/Grafana)
   - Configure SSL/TLS certificates

## Performance Targets

- **Live Latency**: < 1 second (from device to client)
- **Database**: Handle 864M updates/day (1000 devices × 10s frequency)
- **Concurrency**: Support 1000+ concurrent WebSocket connections
- **Uptime**: 99.9% target

## License

MIT
