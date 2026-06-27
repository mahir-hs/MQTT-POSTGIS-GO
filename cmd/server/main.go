package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/yourusername/gps-tracker/internal/api"
	"github.com/yourusername/gps-tracker/internal/cache"
	"github.com/yourusername/gps-tracker/internal/config"
	"github.com/yourusername/gps-tracker/internal/database"
	mqtt "github.com/yourusername/gps-tracker/internal/protocol"
	"github.com/yourusername/gps-tracker/internal/service"
)

func main() {
	// 1. Config
	cfg := config.Load()

	// 2. DB
	db, err := database.NewPostgresDB(cfg.PostgresDSN())
	if err != nil {
		log.Fatal("DB failed:", err)
	}

	fmt.Println("DB connected")

	// // 3. Redis
	cache, err := cache.NewRedisCache(cfg.RedisAddr())
	if err != nil {
		log.Fatal("Redis failed:", err)
	}

	fmt.Println("Redis connected")

	// // // 4. Service layer (IMPORTANT MISSING PIECE)
	locationService := service.NewLocationService(db, cache)

	// 5. Channel (event pipeline)

	// 6. MQTT Client (must be wired properly)

	hub := api.NewWebSocketHub()
	go hub.Run()
	http.HandleFunc("/ws", hub.ServeWS)

	mqttClient, err := mqtt.NewMQTTClient(
		cfg.MQTTBroker,
		cfg.MQTTPort,
		cfg.MQTTUsername,
		cfg.MQTTPassword,
		locationService,
		db,
		hub,
	)
	if err != nil {
		log.Fatal("MQTT init failed:", err)
	}

	// 7. Start MQTT subscription
	go func() {
		if err := mqttClient.Subscribe(context.Background()); err != nil {
			log.Fatal("MQTT subscribe failed:", err)
		}
	}()

	// 8. HTTP + WebSocket server

	go func() {
		log.Println("WebSocket server listening on :8081")
		if err := http.ListenAndServe(":8081", nil); err != nil {
			log.Fatal(err)
		}
	}()
	// Graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	<-sigChan

	log.Println("Shutting down gracefully...")
	mqttClient.Close()
	db.Close()
	cache.Close()
}
