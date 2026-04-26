package services

import (
	"job-vacancy-api/internal/models"
	"job-vacancy-api/internal/repository"

	"github.com/google/uuid"
)

// VacancyService - Serviço de vagas
type VacancyService interface {
	Create(req *models.CreateVacancyRequest) (*models.Vacancy, error)
	GetAll(page, limit int, status string) ([]models.Vacancy, int64, models.Pagination, error)
	GetByID(id uuid.UUID) (*models.Vacancy, error)
	Search(query string, page, limit int) ([]models.Vacancy, int64, models.Pagination, error)
	Update(id uuid.UUID, req *models.UpdateVacancyRequest) (*models.Vacancy, error)
	Delete(id uuid.UUID) error
	GetStatistics() (map[string]interface{}, error)
}

type vacancyService struct {
	repo repository.VacancyRepository
}

// NewVacancyService - Criar novo serviço de vagas
func NewVacancyService(repo repository.VacancyRepository) VacancyService {
	return &vacancyService{repo: repo}
}

// Create - Criar nova vaga
func (s *vacancyService) Create(req *models.CreateVacancyRequest) (*models.Vacancy, error) {
	vacancy := &models.Vacancy{
		Title:        req.Title,
		Description: req.Description,
		Company:      req.Company,
		Location:     req.Location,
		Salary:       req.Salary,
		JobType:      req.JobType,
		WorkModel:    req.WorkModel,
		Requirements: req.Requirements,
		Benefits:     req.Benefits,
		Status:       models.VacancyStatusOpen,
		ExpiresAt:    req.ExpiresAt,
	}

	err := s.repo.Create(vacancy)
	if err != nil {
		return nil, err
	}

	return vacancy, nil
}

// GetAll - Listar vagas
func (s *vacancyService) GetAll(page, limit int, status string) ([]models.Vacancy, int64, models.Pagination, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	vacancies, total, err := s.repo.FindAll(page, limit, status)
	if err != nil {
		return nil, 0, models.Pagination{}, err
	}

	totalPages := int(total) / limit
	if int(total)%limit != 0 {
		totalPages++
	}

	pagination := models.Pagination{
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: totalPages,
	}

	return vacancies, total, pagination, nil
}

// GetByID - Buscar vaga por ID
func (s *vacancyService) GetByID(id uuid.UUID) (*models.Vacancy, error) {
	return s.repo.FindByID(id)
}

// Search - Buscar vagas
func (s *vacancyService) Search(query string, page, limit int) ([]models.Vacancy, int64, models.Pagination, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	vacancies, total, err := s.repo.Search(query, page, limit)
	if err != nil {
		return nil, 0, models.Pagination{}, err
	}

	totalPages := int(total) / limit
	if int(total)%limit != 0 {
		totalPages++
	}

	pagination := models.Pagination{
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: totalPages,
	}

	return vacancies, total, pagination, nil
}

// Update - Atualizar vaga
func (s *vacancyService) Update(id uuid.UUID, req *models.UpdateVacancyRequest) (*models.Vacancy, error) {
	vacancy, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	if req.Title != nil {
		vacancy.Title = *req.Title
	}
	if req.Description != nil {
		vacancy.Description = *req.Description
	}
	if req.Company != nil {
		vacancy.Company = *req.Company
	}
	if req.Location != nil {
		vacancy.Location = *req.Location
	}
	if req.Salary != nil {
		vacancy.Salary = req.Salary
	}
	if req.JobType != nil {
		vacancy.JobType = *req.JobType
	}
	if req.WorkModel != nil {
		vacancy.WorkModel = *req.WorkModel
	}
	if req.Requirements != nil {
		vacancy.Requirements = *req.Requirements
	}
	if req.Benefits != nil {
		vacancy.Benefits = *req.Benefits
	}
	if req.Status != nil {
		vacancy.Status = *req.Status
	}
	if req.ExpiresAt != nil {
		vacancy.ExpiresAt = req.ExpiresAt
	}

	err = s.repo.Update(vacancy)
	if err != nil {
		return nil, err
	}

	return vacancy, nil
}

// Delete - Deletar vaga
func (s *vacancyService) Delete(id uuid.UUID) error {
	return s.repo.Delete(id)
}

// GetStatistics - Obter estatísticas
func (s *vacancyService) GetStatistics() (map[string]interface{}, error) {
	openCount, err := s.repo.CountByStatus("open")
	if err != nil {
		return nil, err
	}

	closedCount, err := s.repo.CountByStatus("closed")
	if err != nil {
		return nil, err
	}

	filledCount, err := s.repo.CountByStatus("filled")
	if err != nil {
		return nil, err
	}

	total := openCount + closedCount + filledCount

	return map[string]interface{}{
		"total":        total,
		"open":         openCount,
		"closed":       closedCount,
		"filled":       filledCount,
	}, nil
}