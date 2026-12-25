package models

import (
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"log/slog"
)

const redacted = "[REDACTED]"

// Credential holds an opaque database credential (password hash, native key or push token).
// It provides accidental-disclosure protection, not encryption or protection
// against reflection/unsafe access to process memory. It performs no validation.
type Credential struct{ value string }

func NewCredential(value string) Credential { return Credential{value: value} }

// Reveal is an explicit handoff to credential-processing code. Never use it in
// responses, diagnostics or logs. Authentication policy is outside this package.
func (c Credential) Reveal() string { return c.value }

func (c Credential) Value() (driver.Value, error) { return c.value, nil }
func (c *Credential) Scan(value any) error {
	// Clear on failure so a reused destination cannot retain an old credential.
	c.value = ""
	switch value := value.(type) {
	case string:
		c.value = value
	case []byte:
		c.value = string(value)
	default:
		return errors.New("credential_storage_type_invalid")
	}
	return nil
}
func (Credential) GormDataType() string           { return "string" }
func (Credential) String() string                 { return redacted }
func (Credential) GoString() string               { return redacted }
func (Credential) Format(state fmt.State, _ rune) { _, _ = io.WriteString(state, redacted) }
func (Credential) LogValue() slog.Value           { return slog.StringValue(redacted) }
func (Credential) MarshalJSON() ([]byte, error)   { return []byte(`"[REDACTED]"`), nil }
func (Credential) MarshalText() ([]byte, error)   { return []byte(redacted), nil }
func (*Credential) UnmarshalJSON([]byte) error {
	return errors.New("credential_deserialization_forbidden")
}
func (*Credential) UnmarshalText([]byte) error {
	return errors.New("credential_deserialization_forbidden")
}
