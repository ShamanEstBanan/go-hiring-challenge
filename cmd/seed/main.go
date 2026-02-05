package main

import (
	"log"

	"github.com/mytheresa/go-hiring-challenge/internal/app"
)

func main() {
	if err := app.RunSeed(); err != nil {
		log.Fatalf("seed failed: %v", err)
	}
}
