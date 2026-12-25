package models

import "time"

// StoredNotification is a raw historical record, not permission to view any
// referenced resource. Visibility/redaction and delivery belong to services.
type StoredNotification struct {
	ID           int64      `gorm:"column:id;primaryKey;autoIncrement:false"`
	UserID       int64      `gorm:"column:user_id"`
	ActorID      int64      `gorm:"column:actor_id"`
	MomentID     *int64     `gorm:"column:moment_id"`
	CommentID    *int64     `gorm:"column:comment_id"`
	FriendshipID *int64     `gorm:"column:friendship_id"`
	Type         string     `gorm:"column:type;type:varchar(40)"`
	DedupeKey    string     `gorm:"column:dedupe_key;type:varchar(180)"`
	ReadAt       *time.Time `gorm:"column:read_at;type:datetime"`
	CreatedAt    time.Time  `gorm:"column:created_at;type:datetime;autoCreateTime:false"`
}

func (StoredNotification) TableName() string { return "moments_notification" }

// PushDevice preserves a registration without deciding ownership transfer,
// eligibility, revocation or delivery. ExpoPushToken is opaque credential data.
type PushDevice struct {
	ID            int64      `gorm:"column:id;primaryKey;autoIncrement:false"`
	UserID        int64      `gorm:"column:user_id"`
	ExpoPushToken Credential `gorm:"column:expo_push_token;type:varchar(200)"`
	Platform      string     `gorm:"column:platform;type:varchar(20)"`
	Enabled       bool       `gorm:"column:enabled"`
	LastSeenAt    time.Time  `gorm:"column:last_seen_at;type:datetime;autoUpdateTime:false"`
	CreatedAt     time.Time  `gorm:"column:created_at;type:datetime;autoCreateTime:false"`
}

func (PushDevice) TableName() string { return "moments_pushdevice" }
