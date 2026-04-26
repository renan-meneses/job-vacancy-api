package repository

import (
	"job-vacancy-api/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// VacancyRepository - Repositório de vagas
type VacancyRepository interface {
	Create(vacancy *models.Vacancy) error
	FindAll(page, limit int, status string) ([]models.Vacancy, int64, error)
	FindByID(id uuid.UUID) (*models.Vacancy, error)
	FindBySlug(slug string) (*models.Vacancy, error)
	Search(query string, page, limit int) ([]models.Vacancy, int64, error)
	Update(vacancy *models.Vacancy) error
	Delete(id uuid.UUID) error
	CountByStatus(status string) (int64, error)
}

type vacancyRepository struct {
	db *gorm.DB
}

// NewVacancyRepository - Criar novo repositório de vagas
func NewVacancyRepository(db *gorm.DB) VacancyRepository {
	return &vacancyRepository{db: db}
}

// Create - Criar nova vaga
func (r *vacancyRepository) Create(vacancy *models.Vacancy) error {
	return r.db.Create(vacancy).Error
}

// FindAll - Listar todas as vagas
func (r *vacancyRepository) FindAll(page, limit int, status string) ([]models.Vacancy, int64, error) {
	var vacancies []models.Vacancy
	var total int64

	query := r.db.Model(&models.Vacancy{})

	if status != "" {
		query = query.Where("status = ?", status)
	}

	// Contar total
	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	// Paginar
	offset := (page - 1) * limit
	err = query.Offset(offset).Limit(limit).Order("created_at DESC").Find(&vacancies).Error
	if err != nil {
		return nil, 0, err
	}

	return vacancies, total, nil
}

// FindByID - Buscar vaga por ID
func (r *vacancyRepository) FindByID(id uuid.UUID) (*models.Vacancy, error) {
	var vacancy models.Vacancy
	err := r.db.First(&vacancy, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &vacancy, nil
}

// FindBySlug - Buscar vaga por slug
func (r *vacancyRepository) FindBySlug(slug string) (*models.Vacancy, error) {
	var vacancy models.Vacancy
	err := r.db.Where("LOWER(REPLACE(title, ' ', '-')) = ?", slug).First(&vacancy).Error
	if err != nil {
		return nil, err
	}
	return &vacancy, nil
}

// Search - Buscar vagas
func (r *vacancyRepository) Search(query string, page, limit int) ([]models.Vacancy, int64, error) {
	var vacancies []models.Vacancy
	var total int64

	searchQuery := "%" + query + "%"
	whereClause := "title ILIKE ? OR description ILIKE ? OR company ILIKE ? OR location ILIKE ?"

	err := r.db.Model(&models.Vacancy{}).
		Where(whereClause, searchQuery, searchQuery, searchQuery, searchQuery).
		Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	err = r.db.Where(whereClause, searchQuery, searchQuery, searchQuery, searchQuery).
		Offset(offset).Limit(limit).Order("created_at DESC").Find(&vacancies).Error
	if err != nil {
		return nil, 0, err
	}

	return vacancies, total, nil
}

// Update - Atualizar vaga
func (r *vacancyRepository) Update(vacancy *models.Vacancy) error {
	return r.db.Save(vacancy).Error
}

// Delete - Deletar vaga
func (r *vacancyRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&models.Vacancy{}, "id = ?", id).Error
}

// CountByStatus - Contar vagas por status
func (r *vacancyRepository) CountByStatus(status string) (int64, error) {
	var count int64
	err := r.db.Model(&models.Vacancy{}).Where("status = ?", status).Count(&count).Error
	return count, err
}