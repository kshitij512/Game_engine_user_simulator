package main

import (
	"GameSimulator/game"
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

func getIntInput(prompt string, defaultValue int) int {
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Print(prompt)
		input, err := reader.ReadString('\n')
		if err != nil {
			fmt.Printf("Error reading input: %v\n", err)
			return defaultValue
		}

		// Clean the input
		input = strings.TrimSpace(input)

		// If user pressed enter without typing, use default
		if input == "" {
			return defaultValue
		}

		// Convert to integer
		value, err := strconv.Atoi(input)
		if err != nil || value <= 0 {
			fmt.Printf("Invalid input. Please enter a positive number.\n")
			continue
		}

		return value
	}
}

func main() {
	fmt.Println("🎮 Game Simulator")
	fmt.Println("=================")

	// Get number of users
	totalUsers := getIntInput("Enter number of users (default: 1000): ", 1000)

	// Get simulation duration
	duration := getIntInput("Enter simulation duration in seconds (default: 10): ", 10)

	fmt.Printf("\nStarting simulation with %d users for %d seconds...\n", totalUsers, duration)
	fmt.Println("Simulating network latency (10-1000ms)...")
	fmt.Println()

	// Create and start game engine
	engine := game.NewGameEngine(
		totalUsers,
		10*time.Millisecond,
		1000*time.Millisecond,
		100*time.Millisecond,
	)

	engine.InitializeUsers()
	engine.Start()

	// Show progress while simulation runs
	fmt.Printf("Simulation running")
	go func() {
		for i := 0; i < duration; i++ {
			time.Sleep(1 * time.Second)
			fmt.Printf(".")
		}
		fmt.Println()
	}()

	// Run for specified duration
	time.Sleep(time.Duration(duration) * time.Second)
	engine.Stop()

	// Display results
	fmt.Println("\n" + strings.Repeat("=", 50))
	if winner := engine.GetWinner(); winner != nil {
		fmt.Printf("🏆 Winner: User %d\n", winner.UserID)
		fmt.Printf("   Answer Time: %v\n", winner.Timestamp.Format("15:04:05.000"))
		fmt.Printf("   Network Latency: %dms\n", winner.LatencyMS)
	} else {
		fmt.Println("❌ No winner found - no correct answers submitted")
	}

	fmt.Printf("\nSimulation completed. Total users: %d\n", engine.GetUserCount())
	fmt.Println(strings.Repeat("=", 50))
}
