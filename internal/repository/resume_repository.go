package repository

import (
	"job-vacancy-api/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ResumeRepository - Repositório de currículos
type ResumeRepository interface {
	Create(resume *models.Resume) error
	FindAll(page, limit int, personID string) ([]models.Resume, int64, error)
	FindByID(id uuid.UUID) (*models.Resume, error)
	FindByPersonID(personID uuid.UUID) ([]models.Resume, error)
	Update(resume *models.Resume) error
	Delete(id uuid.UUID) error
}

// ApplicationRepository - Repositório de candidaturas
type ApplicationRepository interface {
	Create(application *models.Application) error
	FindAll(page, limit int, vacancyID, personID, status string) ([]models.Application, int64, error)
	FindByID(id uuid.UUID) (*models.Application, error)
	Update(application *models.Application) error
	UpdateStatus(id uuid.UUID, status models.ApplicationStatus, notes *string) error
	Delete(id uuid.UUID) error
	CountByVacancy(vacancyID uuid.UUID) (int64, error)
}

type resumeRepository struct {
	db *gorm.DB
}

type applicationRepository struct {
	db *gorm.DB
}

// NewResumeRepository - Criar novo repositório de currículos
func NewResumeRepository(db *gorm.DB) ResumeRepository {
	return &resumeRepository{db: db}
}

// NewApplicationRepository - Criar novo repositório de candidaturas
func NewApplicationRepository(db *gorm.DB) ApplicationRepository {
	return &applicationRepository{db: db}
}

// ==================== Resume Repository ====================

// Create - Criar novo currículo
func (r *resumeRepository) Create(resume *models.Resume) error {
	return r.db.Create(resume).Error
}

// FindAll - Listar todos os currículos
func (r *resumeRepository) FindAll(page, limit int, personID string) ([]models.Resume, int64, error) {
	var resumes []models.Resume
	var total int64

	query := r.db.Model(&models.Resume{})

	if personID != "" {
		query = query.Where("person_id = ?", personID)
	}

	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	err = query.Offset(offset).Limit(limit).Order("created_at DESC").Find(&resumes).Error
	if err != nil {
		return nil, 0, err
	}

	return resumes, total, nil
}

// FindByID - Buscar currículo por ID
func (r *resumeRepository) FindByID(id uuid.UUID) (*models.Resume, error) {
	var resume models.Resume
	err := r.db.Preload("Person").First(&resume, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &resume, nil
}

// FindByPersonID - Buscar currículos por pessoa
func (r *resumeRepository) FindByPersonID(personID uuid.UUID) ([]models.Resume, error) {
	var resumes []models.Resume
	err := r.db.Where("person_id = ?", personID).Order("created_at DESC").Find(&resumes).Error
	if err != nil {
		return nil, err
	}
	return resumes, nil
}

// Update - Atualizar currículo
func (r *resumeRepository) Update(resume *models.Resume) error {
	return r.db.Save(resume).Error
}

// Delete - Deletar currículo
func (r *resumeRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&models.Resume{}, "id = ?", id).Error
}

// ==================== Application Repository ====================

// Create - Criar nova candidatura
func (r *applicationRepository) Create(application *models.Application) error {
	return r.db.Create(application).Error
}

// FindAll - Listar todas as candidaturas
func (r *applicationRepository) FindAll(page, limit int, vacancyID, personID, status string) ([]models.Application, int64, error) {
	var applications []models.Application
	var total int64

	query := r.db.Model(&models.Application{})

	if vacancyID != "" {
		query = query.Where("vacancy_id = ?", vacancyID)
	}
	if personID != "" {
		query = query.Where("person_id = ?", personID)
	}
	if status != "" {
		query = query.Where("status = ?", status)
	}

	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	err = query.Preload("Vacancy").Preload("Person").Preload("Resume").
		Offset(offset).Limit(limit).Order("applied_at DESC").Find(&applications).Error
	if err != nil {
		return nil, 0, err
	}

	return applications, total, nil
}

// FindByID - Buscar candidatura por ID
func (r *applicationRepository) FindByID(id uuid.UUID) (*models.Application, error) {
	var application models.Application
	err := r.db.Preload("Vacancy").Preload("Person").Preload("Resume").First(&application, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &application, nil
}

// Update - Atualizar candidatura
func (r *applicationRepository) Update(application *models.Application) error {
	return r.db.Save(application).Error
}

// UpdateStatus - Atualizar status da candidatura
func (r *applicationRepository) UpdateStatus(id uuid.UUID, status models.ApplicationStatus, notes *string) error {
	updates := map[string]interface{}{
		"status": status,
	}
	if notes != nil {
		updates["notes"] = *notes
	}
	return r.db.Model(&models.Application{}).Where("id = ?", id).Updates(updates).Error
}

// Delete - Deletar candidatura
func (r *applicationRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&models.Application{}, "id = ?", id).Error
}

// CountByVacancy - Contar candidaturas por vaga
func (r *applicationRepository) CountByVacancy(vacancyID uuid.UUID) (int64, error) {
	var count int64
	err := r.db.Model(&models.Application{}).Where("vacancy_id = ?", vacancyID).Count(&count).Error
	return count, err
}