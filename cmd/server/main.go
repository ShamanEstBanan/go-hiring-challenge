package main

import (
	"log"

	"github.com/mytheresa/go-hiring-challenge/internal/app"
)

func main() {
	if err := app.RunServer(); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
