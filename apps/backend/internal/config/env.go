package config

import (
	"fmt"
	"os"
	"strconv"
)

func Value(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}

	return fallback
}

func PositiveInt(name, fallback string) (int, error) {
	value, err := strconv.Atoi(Value(name, fallback))
	if err != nil || value < 1 {
		return 0, fmt.Errorf("%s must be a positive integer", name)
	}

	return value, nil
}
