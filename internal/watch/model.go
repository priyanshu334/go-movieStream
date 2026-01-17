package watch

import "time"

type WatchHistory struct {
	ID              string `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	ProfileID       string `gorm:"index;not null"`
	ContentType     string `gorm:"not null"` // movie | episode
	ContentID       string `gorm:"index;not null"`
	ProgressSeconds int
	UpdatedAt       time.Time
}
