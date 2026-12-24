package observability

import (
	"context"
	"io"
	"log/slog"

	contracts "github.com/goravel/framework/contracts/log"
)

func New(writer io.Writer) *slog.Logger { return slog.New(slog.NewJSONHandler(writer, nil)) }

// FrameworkChannel prevents implicit ORM/framework errors from emitting raw SQL,
// arguments, request dumps or credentials. Application boundaries emit safe codes.
type FrameworkChannel struct{ Logger *slog.Logger }

func (c FrameworkChannel) Handle(string) (contracts.Handler, error) { return frameworkHandler{c}, nil }
func (c FrameworkChannel) Enabled(level contracts.Level) bool {
	return c.Logger.Enabled(context.Background(), level.Level())
}
func (c FrameworkChannel) HandleEntry(entry contracts.Entry) error {
	c.Logger.Log(entry.Context(), entry.Level().Level(), "framework_event", "code", "framework_event")
	return nil
}

// Separate receiver is needed because the framework's Logger and Handler both
// name their method Handle with different signatures.
type frameworkHandler struct{ FrameworkChannel }

func (h frameworkHandler) Handle(entry contracts.Entry) error { return h.HandleEntry(entry) }
