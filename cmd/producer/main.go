package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
)

func main() {
	log.Println("Starting producer")
	for i := 0; i < 10; i++ {
		id := fmt.Sprintf("task-%d", i)
		url := "http://localhost:8080/tasks/" + id
		resp, err := http.Post(url, "application/json", nil)
		if err != nil {
			log.Println("Error: ", err)
		}
		defer resp.Body.Close()
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			log.Println("Error: ", err)
		}
		log.Println("Response: ", string(body))
		log.Println("Response: ", resp.StatusCode)
	}
}
