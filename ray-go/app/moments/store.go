// Package moments provides read-only moment persistence. Every read is raw
// storage access, not user-scoped authorization. Do not expose this store as an
// API without the later authorization service. Nothing reconciles grants here.
package moments

import (
	"context"
	"errors"

	orm "github.com/goravel/framework/contracts/database/orm"
	frameworkerrors "github.com/goravel/framework/errors"
	"ray/ray-go/app/models"
)

var (
	ErrNotFound = errors.New("moment_storage_not_found")
	ErrRead     = errors.New("moment_storage_read_failed")
)

type Store struct{ orm orm.Orm }

func NewStore(database orm.Orm) *Store { return &Store{orm: database} }

func readError(ctx context.Context, err error) error {
	if err == nil {
		return nil
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if errors.Is(err, frameworkerrors.OrmRecordNotFound) {
		return ErrNotFound
	}
	return ErrRead
}

func (s *Store) MomentByID(ctx context.Context, id int64) (*models.Moment, error) {
	var value models.Moment
	if err := s.orm.WithContext(ctx).Query().Where("id", id).FirstOrFail(&value); err != nil {
		return nil, readError(ctx, err)
	}
	return &value, nil
}
func (s *Store) PersonByID(ctx context.Context, id int64) (*models.Person, error) {
	var value models.Person
	if err := s.orm.WithContext(ctx).Query().Where("id", id).FirstOrFail(&value); err != nil {
		return nil, readError(ctx, err)
	}
	return &value, nil
}
func (s *Store) TagsForMoment(ctx context.Context, id int64) ([]models.MomentPerson, error) {
	values := []models.MomentPerson{}
	err := s.orm.WithContext(ctx).Query().Where("moment_id", id).OrderBy("id").Get(&values)
	if err != nil {
		return nil, readError(ctx, err)
	}
	return values, nil
}

// StoredAccessForMoment makes no inference about origin, validity, or rights.
// Missing author rows and stale/unknown rows are returned exactly as stored.
func (s *Store) StoredAccessForMoment(ctx context.Context, id int64) ([]models.StoredMomentAccess, error) {
	values := []models.StoredMomentAccess{}
	err := s.orm.WithContext(ctx).Query().Where("moment_id", id).OrderBy("id").Get(&values)
	if err != nil {
		return nil, readError(ctx, err)
	}
	return values, nil
}
func (s *Store) FriendshipsForUser(ctx context.Context, id int64) ([]models.Friendship, error) {
	values := []models.Friendship{}
	err := s.orm.WithContext(ctx).Query().Where("requester_id", id).OrWhere("addressee_id", id).OrderBy("id").Get(&values)
	if err != nil {
		return nil, readError(ctx, err)
	}
	return values, nil
}
func (s *Store) CommentsForMoment(ctx context.Context, id int64) ([]models.Comment, error) {
	values := []models.Comment{}
	err := s.orm.WithContext(ctx).Query().Where("moment_id", id).OrderBy("created_at").OrderBy("id").Get(&values)
	if err != nil {
		return nil, readError(ctx, err)
	}
	return values, nil
}
func (s *Store) ReactionsForMoment(ctx context.Context, id int64) ([]models.Reaction, error) {
	values := []models.Reaction{}
	err := s.orm.WithContext(ctx).Query().Where("moment_id", id).OrderBy("id").Get(&values)
	if err != nil {
		return nil, readError(ctx, err)
	}
	return values, nil
}
func (s *Store) PhotosForMoment(ctx context.Context, id int64) ([]models.MomentPhoto, error) {
	values := []models.MomentPhoto{}
	err := s.orm.WithContext(ctx).Query().Where("moment_id", id).OrderBy("sort_order").OrderBy("id").Get(&values)
	if err != nil {
		return nil, readError(ctx, err)
	}
	return values, nil
}
