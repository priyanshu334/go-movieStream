package catalog

import "gorm.io/gorm"

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db}
}

func (r *Repository) CreateMoive(m *Movie) error {
	return r.db.Create(m).Error
}

func (r *Repository) ListMovies() ([]Movie, error) {
	var movies []Movie
	err := r.db.Find(&movies).Error
	return movies, err
}

func (r *Repository) CreateSeries(s *Series) error {
	return r.db.Create(s).Error
}

func (r *Repository) GetSeries() ([]Series, error) {
	var series []Series
	err := r.db.Preload("season Episodes").Find(&series).Error
	return series, err
}

func (r *Repository) CreateSeason(season *Season) error {
	return r.db.Create(season).Error
}

func (r *Repository) CreateEpisode(ep *Episode) error {
	return r.db.Create(ep).Error
}
