package main

import (
	"crypto/rand"
	"fmt"
	"log"
	"math/big"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()
	r.POST("/tasks/:id", func(c *gin.Context) {
		id := c.Param("id")
		go executeTask(id)

		c.JSON(http.StatusOK, gin.H{"message": "Task created successfully"})
	})
	r.Run() // listen and serve on 0.0.0.0:8080 (for windows "localhost:8080")
}

func executeTask(id string) {

	log.Println("Task ID: ", id)
	randomInt, err := rand.Int(rand.Reader, big.NewInt(10))
	if err != nil {
		log.Println("Error: ", err)
	}
	time.Sleep(time.Duration(randomInt.Int64()) * time.Second)
	successText := fmt.Sprintf("Task Executed successfully %s | %d", id, randomInt.Int64())
	log.Println(successText)
}
