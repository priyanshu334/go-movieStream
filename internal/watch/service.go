package watch

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo}
}

func (s *Service) UpdateProgress(
	profileID, contentType, contentID string,
	seconds int,
) error {
	h := &WatchHistory{
		ProfileID:       profileID,
		ContentType:     contentType,
		ContentID:       contentID,
		ProgressSeconds: seconds,
	}
	return s.repo.Upsert(h)
}

func (s *Service) ContinueWatching(
	profileID string,
) ([]WatchHistory, error) {
	return s.repo.ContinueWatching(profileID)
}
