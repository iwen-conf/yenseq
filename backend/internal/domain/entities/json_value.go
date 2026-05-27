package entities

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
)

type JSONValue map[string]any

func (v JSONValue) Value() (driver.Value, error) {
	if v == nil {
		return "{}", nil
	}
	data, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	return string(data), nil
}

func (v *JSONValue) Scan(src any) error {
	if v == nil {
		return errors.New("nil json value")
	}
	switch data := src.(type) {
	case nil:
		*v = JSONValue{}
		return nil
	case []byte:
		if len(data) == 0 {
			*v = JSONValue{}
			return nil
		}
		return json.Unmarshal(data, v)
	case string:
		if data == "" {
			*v = JSONValue{}
			return nil
		}
		return json.Unmarshal([]byte(data), v)
	default:
		return errors.New("unsupported json value source")
	}
}
