package watch

import "gorm.io/gorm"

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db}
}

func (r *Repository) Upsert(
	h *WatchHistory,
) error {
	return r.db.
		Where("profile_id = ? AND content_id = ?", h.ProfileID, h.ContentID).
		Assign(h).
		FirstOrCreate(h).
		Error
}

func (r *Repository) ContinueWatching(
	profileID string,
) ([]WatchHistory, error) {
	var list []WatchHistory
	err := r.db.
		Where("profile_id = ?", profileID).
		Order("updated_at desc").
		Limit(10).
		Find(&list).Error
	return list, err
}
