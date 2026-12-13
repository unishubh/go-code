package main

import (
	"log"
)

func main() {
	app, err := InitializeApp()
	if err != nil {
		log.Fatalf("failed to initialize app: %v", err)
	}
	if err := app.Run(""); err != nil {
		log.Fatalf("server exited with error: %v", err)
	}
}
