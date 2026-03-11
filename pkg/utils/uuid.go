package utils

import (
	"strings"

	"github.com/gofrs/uuid/v5"
	"github.com/ranxx/go-server-template/internal/constants"
)

// GenerateUUID generate a new UUIDv7
func GenerateUUID() string {
	uuid, err := uuid.NewV7()
	if err != nil {
		panic(err)
	}

	return uuid.String()
}

// IsRobot checks if the given uid is a robot account
func IsRobot(uid string) bool {
	return strings.HasPrefix(strings.ToLower(uid), constants.RobotUUIDPrefix)
}
