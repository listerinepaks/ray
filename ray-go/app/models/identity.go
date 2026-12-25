package models

import "time"

// These are storage records, not HTTP DTOs or authorization principals. Do not
// embed gorm.Model: Django has no deleted_at or Go-managed created/updated times.
// Relationships use explicit join records and store queries, never implicit
// many-to-many table names or permission expansion.
type User struct {
	ID          int64      `gorm:"column:id;primaryKey;autoIncrement:false"`
	Password    Credential `gorm:"column:password;type:varchar(128)" json:"-" xml:"-"`
	LastLogin   *time.Time `gorm:"column:last_login;type:datetime"`
	IsSuperuser bool       `gorm:"column:is_superuser;type:bool"`
	Username    string     `gorm:"column:username;type:varchar(150)"`
	LastName    string     `gorm:"column:last_name;type:varchar(150)"`
	Email       string     `gorm:"column:email;type:varchar(254)"`
	IsStaff     bool       `gorm:"column:is_staff;type:bool"`
	IsActive    bool       `gorm:"column:is_active;type:bool"`
	DateJoined  time.Time  `gorm:"column:date_joined;type:datetime"`
	FirstName   string     `gorm:"column:first_name;type:varchar(150)"`
}

func (User) TableName() string { return "auth_user" }

type Group struct {
	ID   int64  `gorm:"column:id;primaryKey;autoIncrement:false"`
	Name string `gorm:"column:name;type:varchar(150)"`
}

func (Group) TableName() string { return "auth_group" }

type ContentType struct {
	ID       int64  `gorm:"column:id;primaryKey;autoIncrement:false"`
	AppLabel string `gorm:"column:app_label;type:varchar(100)"`
	Model    string `gorm:"column:model;type:varchar(100)"`
}

func (ContentType) TableName() string { return "django_content_type" }

type Permission struct {
	ID            int64  `gorm:"column:id;primaryKey;autoIncrement:false"`
	ContentTypeID int64  `gorm:"column:content_type_id"`
	Codename      string `gorm:"column:codename;type:varchar(100)"`
	Name          string `gorm:"column:name;type:varchar(255)"`
}

func (Permission) TableName() string { return "auth_permission" }

type UserGroup struct {
	ID      int64 `gorm:"column:id;primaryKey;autoIncrement:false"`
	UserID  int64 `gorm:"column:user_id"`
	GroupID int64 `gorm:"column:group_id"`
}

func (UserGroup) TableName() string { return "auth_user_groups" }

type UserPermission struct {
	ID           int64 `gorm:"column:id;primaryKey;autoIncrement:false"`
	UserID       int64 `gorm:"column:user_id"`
	PermissionID int64 `gorm:"column:permission_id"`
}

func (UserPermission) TableName() string { return "auth_user_user_permissions" }

type GroupPermission struct {
	ID           int64 `gorm:"column:id;primaryKey;autoIncrement:false"`
	GroupID      int64 `gorm:"column:group_id"`
	PermissionID int64 `gorm:"column:permission_id"`
}

func (GroupPermission) TableName() string { return "auth_group_permissions" }

// NativeToken maps DRF's key primary key and unique user_id relationship.
// There is no token ID, expiry, JWT, soft delete or automatic timestamp here.
type NativeToken struct {
	Key     Credential `gorm:"column:key;type:varchar(40);primaryKey;autoIncrement:false" json:"-" xml:"-"`
	Created time.Time  `gorm:"column:created;type:datetime"`
	UserID  int64      `gorm:"column:user_id"`
}

func (NativeToken) TableName() string { return "authtoken_token" }
