package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
)

func main() {
	testURL := "http://192.168.137.70:8080/test"
	uploadURL := "http://192.168.137.70:8080/upload"
	downloadURL := "http://192.168.137.70:8080/download"
	filePath := "test.txt"
	s := runTest(testURL)
	if s {
		uploadFile(uploadURL, filePath)
		downloadFile(downloadURL)
	}
}

/*
	func runTest(testURL string) bool {
		resp, err := http.Get(testURL)
		if err != nil || resp.StatusCode != http.StatusOK {
			fmt.Println("Failed to test slaves:", err)
			return false
		}
		defer resp.Body.Close()

		// Read the response body
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			fmt.Println("Failed to read response body:", err)
			return false
		}

		// Print the response
		fmt.Println("Test Response:", resp.Status)
		fmt.Println("Test Result:", string(body))
		return true
	}
*/
func runTest(testURL string) bool {
	resp, err := http.Get(testURL)
	if err != nil {
		fmt.Println("Failed to test slaves:", err)
		return false
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		fmt.Println("Test failed with HTTP status:", resp.Status)
		return false
	}

	// Read the response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("Failed to read response body:", err)
		return false
	}

	// Print the response
	fmt.Println("Test Response:", resp.Status)
	fmt.Println("Test Result:", string(body))
	return true
}

func uploadFile(uploadURL string, filePath string) {
	fileContent, err := os.ReadFile(filePath)
	if err != nil {
		panic(err)
	}

	binaryContent := []byte(fileContent)

	_, err = http.Post(uploadURL, "application/octet-stream", bytes.NewReader(binaryContent))
	if err != nil {
		panic(err)
	}
}

func downloadFile(downloadURL string) {
	resp, err := http.Get(downloadURL)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	binaryContent, err := io.ReadAll(resp.Body)
	if err != nil {
		panic(err)
	}

	textContent := string(binaryContent)

	err = os.WriteFile("downloadedFile.txt", []byte(textContent), 0644)
	if err != nil {
		panic(err)
	}
}
