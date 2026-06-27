package service

import (
	"context"
	"fmt"
	"time"

	"github.com/yourusername/gps-tracker/internal/cache"
	"github.com/yourusername/gps-tracker/internal/database"
	"github.com/yourusername/gps-tracker/internal/models"
)

type LocationService interface {
	ProcessLocationUpdate(ctx context.Context, imei string, req *models.LocationRequest) error
	GetLatestLocation(ctx context.Context, deviceID string) (*models.LocationResponse, error)
	GetLocationHistory(ctx context.Context, deviceID string, limit int) ([]*models.LocationResponse, error)
	GetAllLiveLocations(ctx context.Context) (map[string]*models.LiveLocation, error)
}

type locationService struct {
	db    database.Database
	cache cache.Cache
}

func NewLocationService(db database.Database, cache cache.Cache) LocationService {
	return &locationService{
		db:    db,
		cache: cache,
	}
}

func (s *locationService) ProcessLocationUpdate(ctx context.Context, imei string, req *models.LocationRequest) error {
	// Step 1: Validate the request
	if err := validateLocationRequest(req); err != nil {
		return fmt.Errorf("invalid location request: %w", err)
	}

	// Step 2: Get or create device
	device, err := s.db.GetDevice(ctx, imei)

	// CASE 1: DB error (real failure)
	if err != nil {
		fmt.Printf("failed to get device: %v", err)
	}

	if device == nil {
		newDevice := &models.Device{
			IMEI:      imei,
			Name:      fmt.Sprintf("Device-%s", imei),
			Status:    "active",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		err := s.db.CreateDevice(ctx, newDevice)
		if err != nil {
			return fmt.Errorf("failed to create device: %w", err)
		}
	}

	device, err = s.db.GetDevice(ctx, imei)
	fmt.Println(device.IMEI)

	// Step 3: Update device status to active
	if err := s.db.UpdateDeviceStatus(ctx, imei, "active"); err != nil {
		fmt.Printf("Failed to update device status: %v", err)
		// Don't fail the whole operation if status update fails
	}

	// Step 4: Create location record
	location := &models.Location{
		DeviceID:   device.ID,
		Latitude:   req.Latitude,
		Longitude:  req.Longitude,
		Altitude:   req.Altitude,
		Speed:      req.Speed,
		Heading:    req.Heading,
		Accuracy:   req.Accuracy,
		Timestamp:  time.Unix(0, req.Timestamp*int64(time.Millisecond)),
		ReceivedAt: time.Now(),
	}

	// Step 5: Store in database
	if err := s.db.InsertLocation(ctx, location); err != nil {
		return fmt.Errorf("failed to insert location: %w", err)
	}

	// Step 6: Update cache with live location (24 hour TTL)
	liveLocation := &models.LiveLocation{
		DeviceID:  device.ID,
		Latitude:  req.Latitude,
		Longitude: req.Longitude,
		Altitude:  req.Altitude,
		Speed:     req.Speed,
		Heading:   req.Heading,
		Timestamp: location.Timestamp,
		UpdatedAt: time.Now(),
	}

	if err := s.cache.SetLiveLocation(ctx, device.ID, liveLocation, 24*time.Hour); err != nil {
		fmt.Printf("Failed to cache live location: %v", err)
		// Don't fail the whole operation if cache fails
	}

	// TODO: Emit WebSocket event to push update to connected clients
	// TODO: Check for geofence violations or alerts

	return nil
}

func (s *locationService) GetLatestLocation(ctx context.Context, deviceID string) (*models.LocationResponse, error) {
	location, err := s.db.GetLatestLocation(ctx, deviceID)
	if err != nil {
		return nil, err
	}

	if location == nil {
		return nil, nil
	}

	return &models.LocationResponse{
		ID:        location.ID,
		DeviceID:  location.DeviceID,
		Latitude:  location.Latitude,
		Longitude: location.Longitude,
		Altitude:  location.Altitude,
		Speed:     location.Speed,
		Heading:   location.Heading,
		Accuracy:  location.Accuracy,
		Timestamp: location.Timestamp,
	}, nil
}

func (s *locationService) GetLocationHistory(ctx context.Context, deviceID string, limit int) ([]*models.LocationResponse, error) {
	locations, err := s.db.GetLocationHistory(ctx, deviceID, limit)
	if err != nil {
		return nil, err
	}

	var responses []*models.LocationResponse
	for _, loc := range locations {
		responses = append(responses, &models.LocationResponse{
			ID:        loc.ID,
			DeviceID:  loc.DeviceID,
			Latitude:  loc.Latitude,
			Longitude: loc.Longitude,
			Altitude:  loc.Altitude,
			Speed:     loc.Speed,
			Heading:   loc.Heading,
			Accuracy:  loc.Accuracy,
			Timestamp: loc.Timestamp,
		})
	}

	return responses, nil
}

func (s *locationService) GetAllLiveLocations(ctx context.Context) (map[string]*models.LiveLocation, error) {
	return s.cache.GetAllLiveLocations(ctx)
}

func validateLocationRequest(req *models.LocationRequest) error {
	// Validate latitude: -90 to 90
	if req.Latitude < -90 || req.Latitude > 90 {
		return fmt.Errorf("invalid latitude: %f", req.Latitude)
	}

	// Validate longitude: -180 to 180
	if req.Longitude < -180 || req.Longitude > 180 {
		return fmt.Errorf("invalid longitude: %f", req.Longitude)
	}

	// Validate accuracy (should be positive)
	if req.Accuracy < 0 {
		return fmt.Errorf("invalid accuracy: %f", req.Accuracy)
	}

	return nil
}
