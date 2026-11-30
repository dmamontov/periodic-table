package main

import (
	"log"
	"os"

	"github.com/dmamontov/periodic-table/apps/backend/internal/models/dataset"
)

func main() {
	reference, err := dataset.ReferenceSource()
	if err != nil {
		log.Fatal(err)
	}

	if _, err := os.Stdout.Write(reference); err != nil {
		log.Fatal(err)
	}
}
