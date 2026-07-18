package model

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
)

type ID string

func (id *ID) Scan(value interface{}) error {
	if value == nil {
		*id = ""
		return nil
	}
	switch v := value.(type) {
	case []byte:
		*id = ID(string(v))
	case string:
		*id = ID(v)
	default:
		return fmt.Errorf("unsupported type for ID: %T", value)
	}
	return nil
}

func (id ID) Value() (driver.Value, error) {
	if id == "" {
		return nil, nil
	}
	return string(id), nil
}

func (id ID) String() string {
	return string(id)
}

func (id ID) MarshalJSON() ([]byte, error) {
	return json.Marshal(string(id))
}

func (id *ID) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	*id = ID(s)
	return nil
}

func (id ID) IsEmpty() bool {
	return id == "" || id == "0" || id == "null"
}

func (id ID) IsUUID() bool {
	_, err := uuid.Parse(string(id))
	return err == nil
}

func NewID(s string) ID {
	return ID(s)
}

func NewUUID() ID {
	return ID(uuid.New().String())
}

// IDFromPtr 安全地从指针获取 ID 值，nil 返回空 ID
func IDFromPtr(p *ID) ID {
	if p == nil {
		return ""
	}
	return *p
}

type OptionalID struct {
	ID    ID
	Valid bool
}

func (id *OptionalID) Scan(value interface{}) error {
	if value == nil {
		id.ID = ""
		id.Valid = false
		return nil
	}
	var result ID
	if err := result.Scan(value); err != nil {
		return err
	}
	id.ID = result
	id.Valid = true
	return nil
}

func (id OptionalID) Value() (driver.Value, error) {
	if !id.Valid {
		return nil, nil
	}
	return id.ID.Value()
}

func (id OptionalID) String() string {
	if !id.Valid {
		return ""
	}
	return id.ID.String()
}

func (id OptionalID) IsEmpty() bool {
	return !id.Valid || id.ID.IsEmpty()
}

func NewOptionalID(id ID) OptionalID {
	return OptionalID{ID: id, Valid: true}
}

func EmptyOptionalID() OptionalID {
	return OptionalID{ID: "", Valid: false}
}

func IDFromUUID(u uuid.UUID) ID {
	return ID(u.String())
}

func IDPtrFromUUID(u *uuid.UUID) *ID {
	if u == nil {
		return nil
	}
	id := ID(u.String())
	return &id
}

func UUIDPtrFromID(id *ID) *uuid.UUID {
	if id == nil || id.IsEmpty() || !id.IsUUID() {
		return nil
	}
	u, err := uuid.Parse(id.String())
	if err != nil {
		return nil
	}
	return &u
}

func UUIDFromID(id ID) uuid.UUID {
	if id.IsEmpty() || !id.IsUUID() {
		return uuid.Nil
	}
	u, err := uuid.Parse(id.String())
	if err != nil {
		return uuid.Nil
	}
	return u
}
