package auth

import "errors"

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo}
}

func (s *Service) Register(email, password string) error {
	hash, err := HashPassword(password)
	if err != nil {
		return err
	}
	user := User{
		Email:        email,
		PasswordHash: hash,
		Role:         "user",
	}
	return s.repo.CreateUser(&user)
}

func (s *Service) Login(email, password string) (string, error) {
	user, err := s.repo.GetByEmail(email)
	if err != nil {
		return "", errors.New("invalid credintials")
	}
	if err := Comparepassword(user.PasswordHash, password); err != nil {
		return "", errors.New("invalid credintials")
	}
	return GenerateToken(user.ID, user.Role)
}
