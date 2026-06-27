package mqtt

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/yourusername/gps-tracker/internal/api"
	"github.com/yourusername/gps-tracker/internal/database"
	"github.com/yourusername/gps-tracker/internal/models"
	"github.com/yourusername/gps-tracker/internal/service"
)

type MQTTClient struct {
	client  mqtt.Client
	service service.LocationService
	db      database.Database
	hub     *api.WebSocketHub
}

func NewMQTTClient(
	broker string,
	port int,
	username,
	password string,
	locationService service.LocationService,
	db database.Database,
	hub *api.WebSocketHub) (*MQTTClient, error) {
	opts := mqtt.NewClientOptions()
	opts.AddBroker(fmt.Sprintf("tcp://%s:%d", broker, port))
	opts.SetUsername(username)
	opts.SetPassword(password)
	opts.SetClientID("gps-tracker-backend")
	opts.SetAutoReconnect(true)
	opts.SetConnectRetry(true)

	client := mqtt.NewClient(opts)
	// Connect
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		// fmt.Println("MQTT token fail")
		return nil, fmt.Errorf("failed to connect to MQTT broker: %w", token.Error())
	} else {
		fmt.Println("mqtt cilent token connected succesfully")
	}

	fmt.Println("Connected to MQTT broker")

	return &MQTTClient{
		client:  client,
		service: locationService,
		db:      db,
		hub:     hub,
	}, nil
}

func (m *MQTTClient) Subscribe(ctx context.Context) error {
	// Subscribe to all device location topics: devices/+/location
	token := m.client.Subscribe("devices/+/location", 1, m.messageHandler)
	if token.Wait() && token.Error() != nil {
		return fmt.Errorf("failed to subscribe to topic: %w", token.Error())
	}
	fmt.Println("Subscribed to MQTT topic: devices/+/location")
	return nil
}

func (m *MQTTClient) messageHandler(client mqtt.Client, msg mqtt.Message) {
	// Parse the incoming MQTT message
	// Topic format: devices/{IMEI}/location
	// Payload: JSON with GPS data

	var req models.LocationRequest
	if err := json.Unmarshal(msg.Payload(), &req); err != nil {
		fmt.Printf("Failed to parse MQTT message: %v", err)
		return
	}

	// Extract IMEI from topic
	// devices/123456789/location -> 123456789
	imei := extractIMEIFromTopic(msg.Topic())
	if imei == "" {
		fmt.Println("Failed to extract IMEI from topic")
		return
	}

	// Process the location update
	ctx := context.Background()
	if err := m.service.ProcessLocationUpdate(ctx, imei, &req); err != nil {
		fmt.Printf("Failed to process location update: %v", err)
		return
	}

	live := &models.LiveLocation{
		DeviceID:  imei,
		Latitude:  req.Latitude,
		Longitude: req.Longitude,
		Altitude:  req.Altitude,
		Speed:     req.Speed,
		Heading:   req.Heading,
		Timestamp: time.Now(),
		UpdatedAt: time.Now(),
	}
	m.hub.BroadcastLocationUpdate(live)
	fmt.Printf("Processed location update from device: %s", imei)
}

func (m *MQTTClient) Close() error {
	m.client.Disconnect(250)
	return nil
}

// TODO: Implement IMEI extraction from topic
func extractIMEIFromTopic(topic string) string {
	parts := strings.Split(topic, "/")

	if len(parts) != 3 {
		return ""
	}

	return parts[1]
}
