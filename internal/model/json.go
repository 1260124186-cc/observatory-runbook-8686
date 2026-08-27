package model

import (
	"encoding/json"
	"fmt"
)

func EncodeObservation(o Observation) ([]byte, error) { return json.Marshal(o) }
func DecodeObservation(data []byte) (Observation, error) {
	var o Observation
	if err := json.Unmarshal(data, &o); err != nil {
		return Observation{}, fmt.Errorf("decode observation: %w", err)
	}
	return o, nil
}
