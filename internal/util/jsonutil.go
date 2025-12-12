package util

import (
	"encoding/json"
	"errors"
	"os"
)

func ReadJSON(path string, out interface{}) error {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil // file missing = empty slice / struct
		}
		return err
	}

	if len(data) == 0 {
		return nil
	}

	return json.Unmarshal(data, out)
}

func WriteJSON(path string, v interface{}) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0o644)
}
