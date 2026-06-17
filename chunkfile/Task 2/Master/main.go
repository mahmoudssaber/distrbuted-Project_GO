package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"ddb/task2/master/types"
)

var slaves []*types.Slave

func createSlaves() []*types.Slave {
	slaves := []*types.Slave{
		// types.NewSlave(1, "192.168.137.201", "9050"),
		types.NewSlave(2, "192.168.137.1", "9051"),
		// types.NewSlave(3, "127.0.0.1", "9052"),
		// types.NewSlave(4, "127.0.0.1", "9053"),
	}
	fmt.Println("Slaves Created")
	return slaves
}

func testSlaves(slaves []*types.Slave) {
	for _, slave := range slaves {
		resp, err := http.Get(fmt.Sprintf("%s/ping", slave.GetURL()))
		if err != nil {
			slave.SetStatus(false)
			fmt.Println(err)
		} else {
			slave.SetStatus(true)
		}
		if resp != nil {
			resp.Body.Close()
		}
	}
	fmt.Println("Test Finsihed")
}

func handleTest(w http.ResponseWriter, r *http.Request) {
	testSlaves(slaves)

	for _, slave := range slaves {
		if !slave.GetStatus() {
			http.Error(w, "Some slaves are not responding", http.StatusInternalServerError)
			return
		}
	}

	slavesJSON, err := json.Marshal(slaves)
	if err != nil {
		http.Error(w, "Failed to marshal JSON", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(slavesJSON)
}

/*
	func handleUpload(w http.ResponseWriter, r *http.Request) {
		// Read the entire file into memory
		binaryContent, err := io.ReadAll(r.Body)
		if err != nil {
			panic(err)
		}

		// Calculate the size of each chunk
		chunkSize := len(binaryContent) / len(slaves)
		if len(binaryContent)%len(slaves) != 0 {
			chunkSize++ // Round up if the division has a remainder
		}

		// Split the file into chunks
		chunks := make([][]byte, len(slaves))
		for i := 0; i < len(slaves); i++ {
			start := i * chunkSize
			end := start + chunkSize
			if end > len(binaryContent) {
				end = len(binaryContent)
			}
			chunks[i] = binaryContent[start:end]
		}

		done := make(chan struct{}, len(slaves))

		// Send each chunk to a slave
		for i, slave := range slaves {
			go func(slave *types.Slave, chunk []byte) {
				defer func() { done <- struct{}{} }()
				resp, err := http.Post(fmt.Sprintf("%s/store", slave.GetURL()), "application/octet-stream", bytes.NewReader(chunk))
				if err != nil {
					fmt.Println(err)
					slave.SetStatus(false)
					return
				}
				defer resp.Body.Close()
			}(slave, chunks[i])
		}

		for i := 0; i < len(slaves); i++ {
			<-done
		}

		fmt.Fprintln(w, "File uploaded successfully")
	}
*/
func handleUpload(w http.ResponseWriter, r *http.Request) {
	// Read the entire file into memory
	binaryContent, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Failed to read file from request", http.StatusInternalServerError)
		return
	}

	// Calculate the size of each chunk
	chunkSize := len(binaryContent) / len(slaves)
	remainder := len(binaryContent) % len(slaves)

	// Split the file into chunks
	chunks := make([][]byte, len(slaves))
	start := 0
	for i := 0; i < len(slaves); i++ {
		end := start + chunkSize
		if i < remainder { // Distribute the remainder among the first 'remainder' chunks
			end++
		}
		if end > len(binaryContent) {
			end = len(binaryContent)
		}
		chunks[i] = binaryContent[start:end]
		start = end
	}

	done := make(chan struct{}, len(slaves))

	// Send each chunk to a slave
	for i, slave := range slaves {
		go func(slave *types.Slave, chunk []byte) {
			defer func() { done <- struct{}{} }()
			resp, err := http.Post(fmt.Sprintf("%s/store", slave.GetURL()), "application/octet-stream", bytes.NewReader(chunk))
			if err != nil {
				fmt.Println(err)
				slave.SetStatus(false)
				return
			}
			defer resp.Body.Close()
		}(slave, chunks[i])
	}

	for i := 0; i < len(slaves); i++ {
		<-done
	}

	fmt.Fprintln(w, "File uploaded successfully")
}

func handleDownload(w http.ResponseWriter, r *http.Request) {
	// Collect chunks from slaves
	chunks := make(chan struct {
		ID    int
		Chunk []byte
	}, len(slaves))

	// Send requests to slaves to retrieve chunks
	for i, slave := range slaves {
		go func(slave *types.Slave, index int) {
			resp, err := http.Get(fmt.Sprintf("%s/retrieve", slave.GetURL()))
			if err != nil {
				fmt.Println(err)
				return
			}
			defer resp.Body.Close()
			chunk, err := io.ReadAll(resp.Body)
			if err != nil {
				fmt.Println(err)
				return
			}
			chunks <- struct {
				ID    int
				Chunk []byte
			}{ID: index, Chunk: chunk}
		}(slave, i)
	}

	// Create a slice to store chunks in order
	allChunks := make([][]byte, len(slaves))

	// Gather chunks and reconstruct the original file
	for i := 0; i < len(slaves); i++ {
		receivedChunk := <-chunks
		allChunks[receivedChunk.ID] = receivedChunk.Chunk
	}

	// Concatenate all chunks to reconstruct the original file
	originalFile := bytes.Join(allChunks, []byte{})

	// Send the reconstructed file to the client
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Write(originalFile)
}

func main() {
	slaves = createSlaves()

	http.HandleFunc("/test", handleTest)
	http.HandleFunc("/upload", handleUpload)
	http.HandleFunc("/download", handleDownload)

	server := &http.Server{
		Addr: ":8080",
	}

	fmt.Println("Server is running on port 8080...")
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		fmt.Printf("Failed to start server: %v\n", err)
	}
}
