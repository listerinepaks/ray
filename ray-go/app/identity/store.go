// Package identity contains read-only legacy identity persistence. It does not
// authenticate, authorize, combine effective permissions or expose HTTP handlers.
package identity

import (
	"context"
	"errors"

	orm "github.com/goravel/framework/contracts/database/orm"
	frameworkerrors "github.com/goravel/framework/errors"
	"ray/ray-go/app/models"
)

var (
	ErrNotFound = errors.New("identity_not_found")
	ErrRead     = errors.New("identity_read_failed")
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
	// No query text, bound values or raw driver errors cross this boundary.
	return ErrRead
}

func (s *Store) UserByID(ctx context.Context, id int64) (*models.User, error) {
	var user models.User
	err := s.orm.WithContext(ctx).Query().Where("id", id).FirstOrFail(&user)
	if err != nil {
		return nil, readError(ctx, err)
	}
	return &user, nil
}

func (s *Store) TokenForUser(ctx context.Context, userID int64) (*models.NativeToken, error) {
	var token models.NativeToken
	err := s.orm.WithContext(ctx).Query().Where("user_id", userID).FirstOrFail(&token)
	if err != nil {
		return nil, readError(ctx, err)
	}
	return &token, nil
}

func (s *Store) GroupsForUser(ctx context.Context, userID int64) ([]models.Group, error) {
	groups := []models.Group{}
	err := s.orm.WithContext(ctx).Query().Model(&models.Group{}).
		Select("auth_group.id", "auth_group.name").
		Join("JOIN auth_user_groups ON auth_user_groups.group_id = auth_group.id").
		Where("auth_user_groups.user_id", userID).OrderBy("auth_group.name").OrderBy("auth_group.id").Get(&groups)
	if err != nil {
		return nil, readError(ctx, err)
	}
	return groups, nil
}

func (s *Store) DirectPermissionsForUser(ctx context.Context, userID int64) ([]models.Permission, error) {
	permissions := []models.Permission{}
	err := s.orm.WithContext(ctx).Query().Model(&models.Permission{}).
		Select("auth_permission.id", "auth_permission.content_type_id", "auth_permission.codename", "auth_permission.name").
		Join("JOIN auth_user_user_permissions ON auth_user_user_permissions.permission_id = auth_permission.id").
		Where("auth_user_user_permissions.user_id", userID).OrderBy("auth_permission.id").Get(&permissions)
	if err != nil {
		return nil, readError(ctx, err)
	}
	return permissions, nil
}

func (s *Store) PermissionsForGroup(ctx context.Context, groupID int64) ([]models.Permission, error) {
	permissions := []models.Permission{}
	err := s.orm.WithContext(ctx).Query().Model(&models.Permission{}).
		Select("auth_permission.id", "auth_permission.content_type_id", "auth_permission.codename", "auth_permission.name").
		Join("JOIN auth_group_permissions ON auth_group_permissions.permission_id = auth_permission.id").
		Where("auth_group_permissions.group_id", groupID).OrderBy("auth_permission.id").Get(&permissions)
	if err != nil {
		return nil, readError(ctx, err)
	}
	return permissions, nil
}

func (s *Store) ContentTypeByID(ctx context.Context, id int64) (*models.ContentType, error) {
	var contentType models.ContentType
	err := s.orm.WithContext(ctx).Query().Where("id", id).FirstOrFail(&contentType)
	if err != nil {
		return nil, readError(ctx, err)
	}
	return &contentType, nil
}
