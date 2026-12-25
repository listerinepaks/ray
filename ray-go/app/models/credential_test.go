package models_test

import (
	"bytes"
	"encoding/gob"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"log"
	"log/slog"
	"strings"
	"testing"

	"ray/ray-go/app/models"
)

func TestCredentialStorageAndRedaction(t *testing.T) {
	secret := "synthetic-credential-sentinel-%Case+[]"
	var credential models.Credential
	for _, input := range []any{secret, []byte(secret)} {
		if err := credential.Scan(input); err != nil {
			t.Fatal(err)
		}
		value, err := credential.Value()
		if err != nil || value != secret || credential.Reveal() != secret {
			t.Fatal("opaque database value changed")
		}
	}
	input := []byte(secret)
	if err := credential.Scan(input); err != nil {
		t.Fatal(err)
	}
	input[0] = 'X'
	if credential.Reveal() != secret {
		t.Fatal("credential aliases driver buffer")
	}
	var diagnostics bytes.Buffer
	for _, format := range []string{"%v", "%+v", "%#v", "%s", "%q", "%x", "%X"} {
		diagnostics.WriteString(fmt.Sprintf(format, credential))
		diagnostics.WriteString(fmt.Sprintf(format, &credential))
	}
	logger := slog.New(slog.NewJSONHandler(&diagnostics, nil))
	logger.Info("credential", "value", credential)
	log.New(&diagnostics, "", 0).Printf("credential=%+v", credential)
	encoded, err := json.Marshal(map[string]any{"value": credential})
	if err != nil {
		t.Fatal(err)
	}
	diagnostics.Write(encoded)
	text, err := credential.MarshalText()
	if err != nil {
		t.Fatal(err)
	}
	diagnostics.Write(text)
	type envelope struct{ Value models.Credential }
	xmlValue, err := xml.Marshal(envelope{credential})
	if err != nil {
		t.Fatal(err)
	}
	diagnostics.Write(xmlValue)
	var binary bytes.Buffer
	if err := gob.NewEncoder(&binary).Encode(credential); err == nil {
		t.Fatal("credential should not be implicitly restorable through gob")
	}
	diagnostics.Write(binary.Bytes())
	if strings.Contains(diagnostics.String(), secret) || !strings.Contains(diagnostics.String(), "[REDACTED]") {
		t.Fatal("credential diagnostic/serialization leak")
	}
	for _, input := range []any{nil, 123, struct{ Value string }{secret}} {
		if err := credential.Scan(input); err == nil || strings.Contains(err.Error(), secret) {
			t.Fatal("invalid storage type accepted or disclosed")
		}
		if credential.Reveal() != "" {
			t.Fatal("failed scan retained credential")
		}
	}
	if err := json.Unmarshal([]byte(`"`+secret+`"`), &credential); err == nil {
		t.Fatal("credential JSON binding permitted")
	}
}
