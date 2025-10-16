package post


import (
"gorm.io/gorm"
)


type Repository struct{ db *gorm.DB }


func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }


func (r *Repository) Create(p *Post) error { return r.db.Create(p).Error }
func (r *Repository) Update(p *Post) error { return r.db.Save(p).Error }
func (r *Repository) Delete(id uint) error { return r.db.Delete(&Post{}, id).Error }
func (r *Repository) FindByID(id uint) (*Post, error) {
var p Post
if err := r.db.First(&p, id).Error; err != nil { return nil, err }
return &p, nil
}
func (r *Repository) List() ([]Post, error) {
var rows []Post
if err := r.db.Order("created_at desc").Find(&rows).Error; err != nil { return nil, err }
return rows, nil
}