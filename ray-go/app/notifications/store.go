// Package notifications provides raw notification/device persistence, not
// visibility policy, push delivery or device lifecycle management. A notification
// reference never establishes permission to access its associated content.
package notifications

import (
	"context"
	"errors"

	orm "github.com/goravel/framework/contracts/database/orm"
	"ray/ray-go/app/models"
)

var ErrRead = errors.New("notification_storage_read_failed")

type Store struct{ orm orm.Orm }

func NewStore(database orm.Orm) *Store { return &Store{orm: database} }

func readError(ctx context.Context) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	// Never expose raw SQL/driver errors or device credentials.
	return ErrRead
}

// NotificationsForUser returns stored recipient rows, including inaccessible
// references. It applies legacy ordering, not API visibility, caps or read marks.
func (s *Store) NotificationsForUser(ctx context.Context, userID int64) ([]models.StoredNotification, error) {
	values := []models.StoredNotification{}
	err := s.orm.WithContext(ctx).Query().Where("user_id", userID).
		OrderByDesc("created_at").OrderByDesc("id").Get(&values)
	if err != nil {
		return nil, readError(ctx)
	}
	return values, nil
}

// DevicesForUser includes disabled registrations. The caller must supply policy
// before delivery; this method never updates last_seen_at or transfers ownership.
func (s *Store) DevicesForUser(ctx context.Context, userID int64) ([]models.PushDevice, error) {
	values := []models.PushDevice{}
	err := s.orm.WithContext(ctx).Query().Where("user_id", userID).
		OrderByDesc("last_seen_at").OrderByDesc("id").Get(&values)
	if err != nil {
		return nil, readError(ctx)
	}
	return values, nil
}
