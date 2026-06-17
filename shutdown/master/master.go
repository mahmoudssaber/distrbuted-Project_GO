package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"sync"
)

var (
	slaveConnections []net.Conn
	mutex            sync.Mutex
)

func main() {
	// Define the port to listen on
	port := "8000" // Change this to the desired port number

	// Start listening for incoming connections
	listener, err := net.Listen("tcp", ":"+port)
	if err != nil {
		fmt.Println("Error listening:", err.Error())
		os.Exit(1)
	}
	defer listener.Close()

	fmt.Println("Master is listening on port", port)

	var wg sync.WaitGroup

	// Start a goroutine to listen for input commands
	go func() {
		scanner := bufio.NewScanner(os.Stdin)
		for scanner.Scan() {
			command := scanner.Text()
			if command == "shutdown" {
				broadcastShutdown()
			} else {
				fmt.Println("Unknown command:", command)
			}
		}
	}()

	// Accept connections
	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Error accepting connection:", err.Error())
			return
		}
		fmt.Println("Connected to slave:", conn.RemoteAddr())

		// Lock the mutex to safely access shared data
		mutex.Lock()
		slaveConnections = append(slaveConnections, conn)
		mutex.Unlock()

		// Handle connections concurrently
		wg.Add(1)
		go handleConnection(conn, &wg)
	}

	// Wait for all connections to finish
	wg.Wait()
}

func handleConnection(conn net.Conn, wg *sync.WaitGroup) {
	defer wg.Done()
	defer conn.Close()

	// Read commands from the slave
	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		command := scanner.Text()
		fmt.Println("Received command from slave:", command)

		// Execute commands
		// Handle other commands if needed
		// For demonstration, we simply print a message
		fmt.Println("Unknown command:", command)
	}
}

func broadcastShutdown() {
	// Lock the mutex to safely access shared data
	mutex.Lock()
	defer mutex.Unlock()

	fmt.Println("Broadcasting shutdown command to all slaves...")

	// Send shutdown command to all connected slaves
	for _, conn := range slaveConnections {
		_, err := fmt.Fprintf(conn, "shutdown\n")
		if err != nil {
			fmt.Printf("Failed to send shutdown command to %s: %v\n", conn.RemoteAddr(), err)
		}
	}

	fmt.Println("Shutdown command sent to all slaves")
}
