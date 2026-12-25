package models

import "time"

// Plain strings preserve stored labels, including unexpected legacy values.
// Constants/authorization rules belong to their later owning domain increments.
type Moment struct {
	ID                       int64        `gorm:"column:id;primaryKey;autoIncrement:false"`
	AuthorID                 int64        `gorm:"column:author_id"`
	MomentType               string       `gorm:"column:moment_type;type:varchar(20)"`
	Kind                     string       `gorm:"column:kind;type:varchar(20)"`
	Date                     CalendarDate `gorm:"column:date;type:date"`
	ObservedAt               *time.Time   `gorm:"column:observed_at;type:datetime"`
	CalculatedLightAt        *time.Time   `gorm:"column:calculated_light_at;type:datetime"`
	Title                    string       `gorm:"column:title;type:varchar(140)"`
	BibleVerse               string       `gorm:"column:bible_verse;type:varchar(300)"`
	Reflection               string       `gorm:"column:reflection;type:text"`
	OriginalLookingAheadNote string       `gorm:"column:original_looking_ahead_note;type:text"`
	LocationName             string       `gorm:"column:location_name;type:varchar(200)"`
	Latitude                 *Decimal6    `gorm:"column:latitude;type:decimal"`
	Longitude                *Decimal6    `gorm:"column:longitude;type:decimal"`
	VisibilityMode           string       `gorm:"column:visibility_mode;type:varchar(20)"`
	CreatedAt                time.Time    `gorm:"column:created_at;type:datetime;autoCreateTime:false"`
	UpdatedAt                time.Time    `gorm:"column:updated_at;type:datetime;autoUpdateTime:false"`
}

func (Moment) TableName() string { return "moments_moment" }

type Person struct {
	ID           int64     `gorm:"column:id;primaryKey;autoIncrement:false"`
	CreatedByID  int64     `gorm:"column:created_by_id"`
	LinkedUserID *int64    `gorm:"column:linked_user_id"`
	Name         string    `gorm:"column:name;type:varchar(120)"`
	ProfilePhoto string    `gorm:"column:profile_photo;type:varchar(100)"`
	Note         string    `gorm:"column:note;type:varchar(140)"`
	CreatedAt    time.Time `gorm:"column:created_at;type:datetime;autoCreateTime:false"`
}

func (Person) TableName() string { return "moments_person" }

type MomentPerson struct {
	ID       int64  `gorm:"column:id;primaryKey;autoIncrement:false"`
	MomentID int64  `gorm:"column:moment_id"`
	PersonID int64  `gorm:"column:person_id"`
	Role     string `gorm:"column:role;type:varchar(20)"`
}

func (MomentPerson) TableName() string { return "moments_momentperson" }

// StoredMomentAccess is a materialized legacy row, NOT an authorization result
// or a proven explicit sharing grant. This schema has no provenance column.
// GrantedByID is nullable and is populated for derived as well as explicit rows.
type StoredMomentAccess struct {
	ID          int64     `gorm:"column:id;primaryKey;autoIncrement:false"`
	MomentID    int64     `gorm:"column:moment_id"`
	UserID      int64     `gorm:"column:user_id"`
	AccessLevel string    `gorm:"column:access_level;type:varchar(20)"`
	GrantedByID *int64    `gorm:"column:granted_by_id"`
	CreatedAt   time.Time `gorm:"column:created_at;type:datetime;autoCreateTime:false"`
}

func (StoredMomentAccess) TableName() string { return "moments_momentaccess" }

type Friendship struct {
	ID          int64      `gorm:"column:id;primaryKey;autoIncrement:false"`
	RequesterID int64      `gorm:"column:requester_id"`
	AddresseeID int64      `gorm:"column:addressee_id"`
	Status      string     `gorm:"column:status;type:varchar(20)"`
	CreatedAt   time.Time  `gorm:"column:created_at;type:datetime;autoCreateTime:false"`
	AcceptedAt  *time.Time `gorm:"column:accepted_at;type:datetime"`
}

func (Friendship) TableName() string { return "moments_friendship" }

type Comment struct {
	ID        int64     `gorm:"column:id;primaryKey;autoIncrement:false"`
	MomentID  int64     `gorm:"column:moment_id"`
	AuthorID  int64     `gorm:"column:author_id"`
	Text      string    `gorm:"column:text;type:text"`
	CreatedAt time.Time `gorm:"column:created_at;type:datetime;autoCreateTime:false"`
	UpdatedAt time.Time `gorm:"column:updated_at;type:datetime;autoUpdateTime:false"`
}

func (Comment) TableName() string { return "moments_comment" }

type Reaction struct {
	ID        int64     `gorm:"column:id;primaryKey;autoIncrement:false"`
	MomentID  int64     `gorm:"column:moment_id"`
	UserID    int64     `gorm:"column:user_id"`
	Type      string    `gorm:"column:type;type:varchar(20)"`
	CreatedAt time.Time `gorm:"column:created_at;type:datetime;autoCreateTime:false"`
}

func (Reaction) TableName() string { return "moments_reaction" }

type MomentPhoto struct {
	ID        int64     `gorm:"column:id;primaryKey;autoIncrement:false"`
	MomentID  int64     `gorm:"column:moment_id"`
	Image     string    `gorm:"column:image;type:varchar(100)"`
	Thumbnail string    `gorm:"column:thumbnail;type:varchar(100)"`
	Caption   string    `gorm:"column:caption;type:varchar(240)"`
	SortOrder int64     `gorm:"column:sort_order"`
	CreatedAt time.Time `gorm:"column:created_at;type:datetime;autoCreateTime:false"`
}

func (MomentPhoto) TableName() string { return "moments_momentphoto" }
