package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
)

// Http endpoint to handle the Get:ping endpoint
func handlePing(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Slave got a test request")
	fmt.Fprintln(w, "Pong")
}

// Http endpoint to handle storing the chunk
func handleStore(w http.ResponseWriter, r *http.Request) {
	binaryContent, err := io.ReadAll(r.Body)
	if err != nil {
		fmt.Println(err)
		http.Error(w, "Failed to read request body", http.StatusInternalServerError)
		return
	}

	// Write the chunk to a file
	err = os.WriteFile("chunk.bin", binaryContent, 0644)
	if err != nil {
		fmt.Println(err)
		http.Error(w, "Failed to store chunk", http.StatusInternalServerError)
		return
	}

	fmt.Println("Chunk stored successfully")
}

// Http endpoint to handle retrieving the chunk
func handleRetrieve(w http.ResponseWriter, r *http.Request) {
	// Read the chunk from file
	binaryContent, err := os.ReadFile("chunk.bin")
	if err != nil {
		fmt.Println(err)
		http.Error(w, "Failed to retrieve chunk", http.StatusInternalServerError)
		return
	}

	// Send the chunk as response
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Write(binaryContent)
}

func main() {
	http.HandleFunc("/ping", handlePing)
	http.HandleFunc("/store", handleStore)
	http.HandleFunc("/retrieve", handleRetrieve)

	fmt.Println("Slave server is running on port 9050...")
	http.ListenAndServe(":9050", nil)
}
