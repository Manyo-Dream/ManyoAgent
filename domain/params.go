package domain

import (
	"encoding/json"
	"fmt"
)

// UnmarshalParams deserializes JSON tool arguments into the requested type.
func UnmarshalParams[T any](args string) (T, error) {
	var p T
	if err := json.Unmarshal([]byte(args), &p); err != nil {
		return p, fmt.Errorf("parse params: %w", err)
	}
	return p, nil
}
