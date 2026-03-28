package common

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"

	"gorm.io/gorm"
)

type BaseModel struct {
	ID        string         `json:"id" gorm:"type:uuid;primaryKey;default:uuidv7();check:id_uuid_v7,(get_byte(uuid_send(id), 6) >> 4) = 7"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"deleted_at,omitempty" gorm:"index"`
}

func JSONValue[T any](value T) (driver.Value, error) {
	b, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	return b, nil
}

func ScanJSON[T any](value interface{}, out *T, typeName string) error {
	if value == nil {
		var zero T
		*out = zero
		return nil
	}

	var raw []byte
	switch v := value.(type) {
	case []byte:
		raw = v
	case string:
		raw = []byte(v)
	default:
		return fmt.Errorf("unsupported Scan type for %s: %T", typeName, value)
	}

	if len(raw) == 0 {
		var zero T
		*out = zero
		return nil
	}

	return json.Unmarshal(raw, out)
}
