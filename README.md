Game Simulator 🎮
A high-performance concurrent game simulator built in Go that simulates multiple users answering questions with realistic network latency.

Features
Concurrent User Simulation: Handles thousands of concurrent users efficiently

Network Latency Simulation: Realistic network delay simulation (10-1000ms)

Winner Determination: Finds the user who answered correctly with the earliest timestamp

CLI Interface: Simple command-line interface for configuration

Customizable Parameters: Adjust number of users, latency, duration, and more

How It Works
The simulator creates N virtual users with unique IDs

Each user periodically generates answers (25% chance of being correct)

Network latency is simulated for each user action

The system identifies the winner based on the earliest correct answer

Results are displayed with user ID, answer time, and simulated latency

Installation
Ensure you have Go installed (version 1.16 or higher)

Clone the repository:

bash
git clone https://github.com/kshitij512/Game_engine_user_simulator.git
cd Game_engine_user_simulator
Build the project:

bash
go build -o game-simulator
Usage
Run the simulator with interactive prompts:

bash
./game-simulator
Or run with specific parameters:

bash
# Run with 5000 users for 15 seconds
./game-simulator << EOF
5000
15
EOF
Configuration Options
When running interactively, you can configure:

Number of users (default: 1000)

Simulation duration in seconds (default: 10)

Minimum network latency in ms (default: 10)

Maximum network latency in ms (default: 1000)

Action interval in ms (default: 100)

Chance of correct answer (default: 0.25)

Output Example
text
🎮 Game Simulator
=================

Enter number of users (default: 1000): 2000
Enter simulation duration in seconds (default: 10): 5

Starting simulation with 2000 users for 5 seconds...
Simulating network latency (10-1000ms)...

Simulation running.....

==================================================
🏆 Winner: User 1274
   Answer Time: 15:04:05.123
   Network Latency: 42ms

Simulation completed. Total users: 2000
==================================================
Technical Details
Built with Go's concurrency features (goroutines, channels)

Uses semaphore pattern to control concurrent goroutines

Implements proper context cancellation for graceful shutdown

Non-blocking architecture ensures smooth performance
