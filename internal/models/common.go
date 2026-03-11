package models

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
)

func scan(dst, value interface{}) error {
	data, ok := value.([]byte)
	if !ok {
		return fmt.Errorf("Failed to unmarshal JSON value %v", value)
	}
	return json.Unmarshal(data, dst)
}

func value(value interface{}) (driver.Value, error) {
	return json.Marshal(value)
}

// Slice slice
type Slice[Value any] []Value

// Scan scan
func (s *Slice[Value]) Scan(value interface{}) error {
	return scan(s, value)
}

// Value value
func (s *Slice[Value]) Value() (driver.Value, error) {
	return value(s)
}
