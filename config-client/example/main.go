package main

import (
	"flag"
	"fmt"
	"time"

	sdk "config-client"
)

func main() {
	// command version flag
	version := flag.String("version", "1.0.0", "The version of the client")
	polling := flag.Bool("poll", false, "Is get config need to run periodically")
	flag.Parse()

	// Create a new client
	client := sdk.NewClient(
		"http://localhost:8080", // server URL
		"order-service",         // app name
		"f2395be0cefe4c51b860815719c3e4f25deca3e3866dc7045d52f0eb12b8981f", // app token
		map[string]string{ // metadata
			"region":     "us-west",
			"version":    *version,
			"instance":   "dev-01",
			"datacenter": "us-west-1",
		},
	)

	fmt.Println("Config Client Example")

	// Set additional metadata
	// These metadata can be used for rollout targetting criteria
	// The backend can publish config for all client that match the criteria (release=canary)
	// The client that does not have the metadata will not get the config
	client.SetMetadata("release", "canary")

	for {
		// Try to get configuration
		fmt.Println("\nAttempting to get configuration...")
		config, err := client.GetConfig()
		if err != nil {
			fmt.Printf("Failed to get config: %v\n", err)
			fmt.Println(" This is expected if no configuration has been published yet.")
		} else {
			fmt.Printf("Config received successfully!\n")
			fmt.Printf(" Version: %d\n", config.Version)
			fmt.Printf(" Data: %s\n", config.Data)
		}

		if !*polling {
			break
		}

		time.Sleep(3 * time.Second)
	}

	// Send a heartbeat
	fmt.Println("\nSending heartbeat...")
	err := client.SendHeartbeat("1.0.0")
	if err != nil {
		fmt.Printf("Heartbeat failed: %v\n", err)
	} else {
		fmt.Println("Heartbeat sent successfully!")
	}

	// Start periodic heartbeat
	fmt.Println("\nStarting periodic heartbeat (every 30 seconds)...")
	client.StartHeartbeat("1.0.0", 30*time.Second)
	fmt.Println("Heartbeat started in background")

	// Keep the program running for a while to see heartbeats
	fmt.Println("\nKeeping program alive for 2 minutes to demonstrate heartbeats...")
	time.Sleep(2 * time.Minute)

	fmt.Println("\nExample completed!")
}
