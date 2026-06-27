package main

import (
	"fmt"
	"math/rand"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

func main() {
	opts := mqtt.NewClientOptions()
	opts.AddBroker("tcp://localhost:1883")
	opts.SetClientID("mock-device-123")

	client := mqtt.NewClient(opts)

	if token := client.Connect(); token.Wait() && token.Error() != nil {
		panic(token.Error())
	}

	fmt.Println("Mock device connected to MQTT")

	lat := 23.8103
	lng := 90.4125

	for {
		// simulate movement
		lat += (rand.Float64() - 0.5) * 0.001
		lng += (rand.Float64() - 0.5) * 0.001

		payload := fmt.Sprintf(`{
			"latitude": %.6f,
			"longitude": %.6f,
			"altitude": 5,
			"speed": 40,
			"heading": 90,
			"accuracy": 10,
			"timestamp": %d
		}`, lat, lng, time.Now().UnixMilli())

		topic := "devices/123/location"

		token := client.Publish(topic, 0, false, payload)
		token.Wait()

		fmt.Println("sent:", payload)

		time.Sleep(2 * time.Second)
	}
}
