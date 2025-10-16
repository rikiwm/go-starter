package menu

import (
	"gorm.io/gorm"
)

type Repository struct{ db *gorm.DB }

func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) Create(m *Menu) error { return r.db.Create(m).Error }
func (r *Repository) Update(m *Menu) error { return r.db.Save(m).Error }
func (r *Repository) Delete(id uint) error { return r.db.Delete(&Menu{}, id).Error }
func (r *Repository) FindByID(id uint) (*Menu, error) {
	var m Menu
	if err := r.db.First(&m, id).Error; err != nil {
		return nil, err
	}
	return &m, nil
}
func (r *Repository) List() ([]Menu, error) {
	var rows []Menu
	if err := r.db.Order("`order` asc, name asc").Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}
