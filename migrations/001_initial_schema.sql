-- Create ENUM types
CREATE TYPE device_status AS ENUM ('active', 'inactive', 'offline');

-- Devices table
CREATE TABLE devices (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  imei VARCHAR(20) UNIQUE NOT NULL,
  name VARCHAR(255) NOT NULL,
  status device_status DEFAULT 'active',
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_devices_imei ON devices(imei);
CREATE INDEX idx_devices_status ON devices(status);

-- Locations table (regular table, will be converted to TimescaleDB hypertable)
CREATE TABLE locations (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  device_id UUID NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
  latitude DECIMAL(10, 8) NOT NULL,
  longitude DECIMAL(11, 8) NOT NULL,
  altitude DECIMAL(10, 2),
  speed DECIMAL(10, 2),
  heading DECIMAL(6, 2),
  accuracy DECIMAL(10, 2),
  timestamp TIMESTAMP NOT NULL,
  received_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- TimescaleDB setup (run after basic tables are created)
-- SELECT create_hypertable('locations', 'timestamp', if_not_exists => TRUE);

-- Indexes for time-series queries
CREATE INDEX idx_locations_device_id_timestamp ON locations(device_id, timestamp DESC);
CREATE INDEX idx_locations_timestamp ON locations(timestamp DESC);

-- Partition by device_id for better query performance
-- This helps when querying location history for specific devices