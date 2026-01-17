package catalog

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo}
}

func (s *Service) AddMovie(
	title, desc string,
	duration, year int,
) error {
	movie := &Movie{
		Title:       title,
		Description: desc,
		Duration:    duration,
		ReleaseYear: year,
	}
	return s.repo.CreateMoive(movie)
}

func (s *Service) GetMovies() ([]Movie, error) {
	return s.repo.ListMovies()
}

func (s *Service) Addseries(title, desc string) error {
	series := &Series{
		Title:       title,
		Description: desc,
	}
	return s.repo.CreateSeries(series)
}

func (s *Service) ListSeries() ([]Series, error) {
	return s.repo.GetSeries()
}

func (s *Service) AddSeason(seriseID string, number int) error {
	season := &Season{
		SeriesID:     seriseID,
		SeasonNumber: number,
	}
	return s.repo.CreateSeason(season)
}
func (s *Service) AddEpisode(
	seasonID string,
	number int,
	title string,
	duration int,
) error {
	ep := &Episode{
		SeasonID:      seasonID,
		EpisodeNumber: number,
		Title:         title,
		Duration:      duration,
	}

	return s.repo.CreateEpisode(ep)
}
