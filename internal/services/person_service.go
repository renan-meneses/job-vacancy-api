package services

import (
	"errors"
	"job-vacancy-api/internal/models"
	"job-vacancy-api/internal/repository"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// PersonService - Serviço de pessoas
type PersonService interface {
	Create(req *models.CreatePersonRequest) (*models.Person, error)
	GetAll(page, limit int, status string) ([]models.Person, int64, models.Pagination, error)
	GetByID(id uuid.UUID) (*models.Person, error)
	GetWithDetails(id uuid.UUID) (*models.Person, error)
	Search(query string, page, limit int) ([]models.Person, int64, models.Pagination, error)
	Update(id uuid.UUID, req *models.UpdatePersonRequest) (*models.Person, error)
	Delete(id uuid.UUID) error
	AddSkill(personID uuid.UUID, req *models.AddSkillRequest) (*models.PersonSkill, error)
	RemoveSkill(personID, personSkillID uuid.UUID) error
	AddExperience(personID uuid.UUID, req *models.AddExperienceRequest) (*models.Experience, error)
	UpdateExperience(experienceID uuid.UUID, req *models.AddExperienceRequest) (*models.Experience, error)
	DeleteExperience(personID, experienceID uuid.UUID) error
	AddEducation(personID uuid.UUID, req *models.AddEducationRequest) (*models.Education, error)
	UpdateEducation(educationID uuid.UUID, req *models.AddEducationRequest) (*models.Education, error)
	DeleteEducation(personID, educationID uuid.UUID) error
}

type personService struct {
	repo repository.PersonRepository
}

// NewPersonService - Criar novo serviço de pessoas
func NewPersonService(repo repository.PersonRepository) PersonService {
	return &personService{repo: repo}
}

// Create - Criar nova pessoa
func (s *personService) Create(req *models.CreatePersonRequest) (*models.Person, error) {
	// Verificar se email já existe
	existing, err := s.repo.FindByEmail(req.Email)
	if err == nil && existing != nil {
		return nil, errors.New("email já cadastrado")
	}

	// Verificar CPF se fornecido
	if req.CPF != nil {
		existing, err := s.repo.FindByCPF(*req.CPF)
		if err == nil && existing != nil {
			return nil, errors.New("cpf já cadastrado")
		}
	}

	person := &models.Person{
		FirstName:    req.FirstName,
		LastName:     req.LastName,
		Email:        req.Email,
		Phone:        req.Phone,
		CPF:          req.CPF,
		DateOfBirth:  req.DateOfBirth,
		LinkedInURL:  req.LinkedInURL,
		GitHubURL:    req.GitHubURL,
		PortfolioURL: req.PortfolioURL,
		City:         req.City,
		State:        req.State,
		Country:      req.Country,
		Bio:          req.Bio,
		Summary:      req.Summary,
		Status:       models.PersonStatusActive,
	}

	err = s.repo.Create(person)
	if err != nil {
		return nil, err
	}

	return person, nil
}

// GetAll - Listar pessoas
func (s *personService) GetAll(page, limit int, status string) ([]models.Person, int64, models.Pagination, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	people, total, err := s.repo.FindAll(page, limit, status)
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

	return people, total, pagination, nil
}

// GetByID - Buscar pessoa por ID
func (s *personService) GetByID(id uuid.UUID) (*models.Person, error) {
	return s.repo.FindByID(id)
}

// GetWithDetails - Buscar pessoa com detalhes (skills, experiências, etc)
func (s *personService) GetWithDetails(id uuid.UUID) (*models.Person, error) {
	return s.repo.GetWithDetails(id)
}

// Search - Buscar pessoas
func (s *personService) Search(query string, page, limit int) ([]models.Person, int64, models.Pagination, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	people, total, err := s.repo.Search(query, page, limit)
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

	return people, total, pagination, nil
}

// Update - Atualizar pessoa
func (s *personService) Update(id uuid.UUID, req *models.UpdatePersonRequest) (*models.Person, error) {
	person, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("pessoa não encontrada")
		}
		return nil, err
	}

	if req.FirstName != nil {
		person.FirstName = *req.FirstName
	}
	if req.LastName != nil {
		person.LastName = *req.LastName
	}
	if req.Email != nil {
		person.Email = *req.Email
	}
	if req.Phone != nil {
		person.Phone = req.Phone
	}
	if req.CPF != nil {
		person.CPF = req.CPF
	}
	if req.DateOfBirth != nil {
		person.DateOfBirth = req.DateOfBirth
	}
	if req.LinkedInURL != nil {
		person.LinkedInURL = req.LinkedInURL
	}
	if req.GitHubURL != nil {
		person.GitHubURL = req.GitHubURL
	}
	if req.PortfolioURL != nil {
		person.PortfolioURL = req.PortfolioURL
	}
	if req.City != nil {
		person.City = req.City
	}
	if req.State != nil {
		person.State = req.State
	}
	if req.Country != nil {
		person.Country = req.Country
	}
	if req.Bio != nil {
		person.Bio = req.Bio
	}
	if req.Summary != nil {
		person.Summary = req.Summary
	}
	if req.Status != nil {
		person.Status = *req.Status
	}

	err = s.repo.Update(person)
	if err != nil {
		return nil, err
	}

	return person, nil
}

// Delete - Deletar pessoa
func (s *personService) Delete(id uuid.UUID) error {
	return s.repo.Delete(id)
}

// AddSkill - Adicionar habilidade
func (s *personService) AddSkill(personID uuid.UUID, req *models.AddSkillRequest) (*models.PersonSkill, error) {
	// Verificar se pessoa existe
	_, err := s.repo.FindByID(personID)
	if err != nil {
		return nil, errors.New("pessoa não encontrada")
	}

	skill := &models.PersonSkill{
		PersonID: personID,
		Level:    req.Level,
	}

	// Criar skill
	skill.Skill = models.Skill{
		Name:     req.Name,
		Category: req.Category,
	}

	err = s.repo.AddSkill(personID, skill)
	if err != nil {
		return nil, err
	}

	return skill, nil
}

// RemoveSkill - Remover habilidade
func (s *personService) RemoveSkill(personID, personSkillID uuid.UUID) error {
	return s.repo.RemoveSkill(personSkillID)
}

// AddExperience - Adicionar experiência
func (s *personService) AddExperience(personID uuid.UUID, req *models.AddExperienceRequest) (*models.Experience, error) {
	experience := &models.Experience{
		PersonID:    personID,
		Title:       req.Title,
		Company:     req.Company,
		Location:    req.Location,
		StartDate:   req.StartDate,
		EndDate:     req.EndDate,
		IsCurrent:   req.IsCurrent,
		Description: req.Description,
	}

	err := s.repo.AddExperience(personID, experience)
	if err != nil {
		return nil, err
	}

	return experience, nil
}

// UpdateExperience - Atualizar experiência
func (s *personService) UpdateExperience(experienceID uuid.UUID, req *models.AddExperienceRequest) (*models.Experience, error) {
	experience := &models.Experience{
		ID:          experienceID,
		Title:       req.Title,
		Company:     req.Company,
		Location:    req.Location,
		StartDate:   req.StartDate,
		EndDate:     req.EndDate,
		IsCurrent:   req.IsCurrent,
		Description: req.Description,
	}

	err := s.repo.UpdateExperience(experience)
	if err != nil {
		return nil, err
	}

	return experience, nil
}

// DeleteExperience - Deletar experiência
func (s *personService) DeleteExperience(personID, experienceID uuid.UUID) error {
	return s.repo.DeleteExperience(experienceID)
}

// AddEducation - Adicionar educação
func (s *personService) AddEducation(personID uuid.UUID, req *models.AddEducationRequest) (*models.Education, error) {
	education := &models.Education{
		PersonID:    personID,
		Institution: req.Institution,
		Degree:      req.Degree,
		Field:       req.Field,
		StartDate:   req.StartDate,
		EndDate:     req.EndDate,
		IsCurrent:   req.IsCurrent,
		Description: req.Description,
	}

	err := s.repo.AddEducation(personID, education)
	if err != nil {
		return nil, err
	}

	return education, nil
}

// UpdateEducation - Atualizar educação
func (s *personService) UpdateEducation(educationID uuid.UUID, req *models.AddEducationRequest) (*models.Education, error) {
	education := &models.Education{
		ID:          educationID,
		Institution: req.Institution,
		Degree:      req.Degree,
		Field:       req.Field,
		StartDate:   req.StartDate,
		EndDate:     req.EndDate,
		IsCurrent:   req.IsCurrent,
		Description: req.Description,
	}

	err := s.repo.UpdateEducation(education)
	if err != nil {
		return nil, err
	}

	return education, nil
}

// DeleteEducation - Deletar educação
func (s *personService) DeleteEducation(personID, educationID uuid.UUID) error {
	return s.repo.DeleteEducation(educationID)
}