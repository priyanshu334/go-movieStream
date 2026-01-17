package catalog

import "time"

type Movie struct {
	ID          string `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	Title       string `gorm:"not null"`
	Description string
	Duration    int // minutes
	ReleaseYear int
	CreatedAt   time.Time
}

type Series struct {
	ID          string `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	Title       string `gorm:"not null"`
	Description string
	Seasons     []Season
	CreatedAt   time.Time
}

type Season struct {
	ID           string `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	SeriesID     string `gorm:"index;not null"`
	SeasonNumber int
	Episodes     []Episode
}

type Episode struct {
	ID            string `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	SeasonID      string `gorm:"index;not null"`
	EpisodeNumber int
	Title         string
	Duration      int
}
