package database

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yourusername/gps-tracker/internal/models"
)

type Database interface {
	// Device operations
	GetDevice(ctx context.Context, imei string) (*models.Device, error)
	CreateDevice(ctx context.Context, device *models.Device) error
	UpdateDeviceStatus(ctx context.Context, imei string, status string) error

	// Location operations
	InsertLocation(ctx context.Context, location *models.Location) error
	GetLatestLocation(ctx context.Context, deviceID string) (*models.Location, error)
	GetLocationHistory(ctx context.Context, deviceID string, limit int) ([]*models.Location, error)

	// Health check
	Health(ctx context.Context) error
	Close() error
}

type PostgresDB struct {
	pool *pgxpool.Pool
}

func NewPostgresDB(connString string) (*PostgresDB, error) {
	pool, err := pgxpool.New(context.Background(), connString)
	if err != nil {
		return nil, fmt.Errorf("failed to create connection pool: %w", err)
	}

	if err := pool.Ping(context.Background()); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return &PostgresDB{pool: pool}, nil
}

func (db *PostgresDB) GetDevice(ctx context.Context, imei string) (*models.Device, error) {
	query := `
		SELECT id, imei, name, status, created_at, updated_at
		FROM devices
		WHERE imei = $1
	`

	device := &models.Device{}

	err := db.pool.QueryRow(ctx, query, imei).Scan(
		&device.ID,
		&device.IMEI,
		&device.Name,
		&device.Status,
		&device.CreatedAt,
		&device.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return device, nil
}

func (db *PostgresDB) CreateDevice(ctx context.Context, device *models.Device) error {
	query := `
		INSERT INTO devices (imei, name, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id
	`

	err := db.pool.QueryRow(ctx, query,
		device.IMEI,
		device.Name,
		device.Status,
		device.CreatedAt,
		device.UpdatedAt,
	).Scan(&device.ID)

	if err != nil {
		return err
	}

	return nil
}

func (db *PostgresDB) UpdateDeviceStatus(ctx context.Context, imei string, status string) error {
	query := `
		UPDATE devices
		SET status = $1, updated_at = $2
		WHERE imei = $3
	`

	_, err := db.pool.Exec(ctx, query, status, time.Now(), imei)
	if err != nil {
		return fmt.Errorf("update device status failed: %w", err)
	}

	return nil
}

func (db *PostgresDB) InsertLocation(ctx context.Context, location *models.Location) error {
	query := `
		INSERT INTO locations (
			device_id, latitude, longitude, altitude,
			speed, heading, accuracy, timestamp, received_at
		)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
	`

	_, err := db.pool.Exec(ctx, query,
		location.DeviceID,
		location.Latitude,
		location.Longitude,
		location.Altitude,
		location.Speed,
		location.Heading,
		location.Accuracy,
		location.Timestamp,
		location.ReceivedAt,
	)

	if err != nil {
		return fmt.Errorf("insert location failed: %w", err)
	}

	return nil
}

func (db *PostgresDB) GetLatestLocation(ctx context.Context, deviceID string) (*models.Location, error) {
	query := `
		SELECT id, device_id, latitude, longitude, altitude,
		       speed, heading, accuracy, timestamp, received_at
		FROM locations
		WHERE device_id = $1
		ORDER BY timestamp DESC
		LIMIT 1
	`

	loc := &models.Location{}

	err := db.pool.QueryRow(ctx, query, deviceID).Scan(
		&loc.ID,
		&loc.DeviceID,
		&loc.Latitude,
		&loc.Longitude,
		&loc.Altitude,
		&loc.Speed,
		&loc.Heading,
		&loc.Accuracy,
		&loc.Timestamp,
		&loc.ReceivedAt,
	)

	if err != nil {
		return nil, err
	}

	return loc, nil
}

func (db *PostgresDB) GetLocationHistory(ctx context.Context, deviceID string, limit int) ([]*models.Location, error) {
	query := `
		SELECT id, device_id, latitude, longitude, altitude,
		       speed, heading, accuracy, timestamp, received_at
		FROM locations
		WHERE device_id = $1
		ORDER BY timestamp DESC
		LIMIT $2
	`

	rows, err := db.pool.Query(ctx, query, deviceID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var locations []*models.Location

	for rows.Next() {
		loc := &models.Location{}

		err := rows.Scan(
			&loc.ID,
			&loc.DeviceID,
			&loc.Latitude,
			&loc.Longitude,
			&loc.Altitude,
			&loc.Speed,
			&loc.Heading,
			&loc.Accuracy,
			&loc.Timestamp,
			&loc.ReceivedAt,
		)
		if err != nil {
			return nil, err
		}

		locations = append(locations, loc)
	}

	return locations, nil
}

func (db *PostgresDB) Health(ctx context.Context) error {
	return db.pool.Ping(ctx)
}

func (db *PostgresDB) Close() error {
	db.pool.Close()
	return nil
}
