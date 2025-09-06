package utils

import (
	"github.com/google/uuid"
)

// GenerateID genera un ID único usando UUID
func GenerateID() string {
	return uuid.New().String()
}
