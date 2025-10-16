package post

import (
	"errors"
)

type Service struct{ repo *Repository }

func NewService(r *Repository) *Service { return &Service{repo: r} }

func (s *Service) Create(p *Post) error            { return s.repo.Create(p) }
func (s *Service) Update(p *Post) error            { return s.repo.Update(p) }
func (s *Service) Delete(id uint) error            { return s.repo.Delete(id) }
func (s *Service) FindByID(id uint) (*Post, error) { return s.repo.FindByID(id) }
func (s *Service) List() ([]Post, error)           { return s.repo.List() }
func (s *Service) CheckOwnerOrAdmin(postOwnerID, userID uint, role string) error {
	if role == "admin" {
		return nil
	}
	if postOwnerID != userID {
		return errors.New("forbidden")
	}
	return nil
}
