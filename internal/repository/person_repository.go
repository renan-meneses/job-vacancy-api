package repository

import (
	"job-vacancy-api/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// PersonRepository - Repositório de pessoas
type PersonRepository interface {
	Create(person *models.Person) error
	FindAll(page, limit int, status string) ([]models.Person, int64, error)
	FindByID(id uuid.UUID) (*models.Person, error)
	FindByEmail(email string) (*models.Person, error)
	FindByCPF(cpf string) (*models.Person, error)
	Search(query string, page, limit int) ([]models.Person, int64, error)
	Update(person *models.Person) error
	Delete(id uuid.UUID) error
	AddSkill(personID uuid.UUID, skill *models.PersonSkill) error
	RemoveSkill(personSkillID uuid.UUID) error
	AddExperience(personID uuid.UUID, experience *models.Experience) error
	UpdateExperience(experience *models.Experience) error
	DeleteExperience(experienceID uuid.UUID) error
	AddEducation(personID uuid.UUID, education *models.Education) error
	UpdateEducation(education *models.Education) error
	DeleteEducation(educationID uuid.UUID) error
	GetWithDetails(id uuid.UUID) (*models.Person, error)
}

type personRepository struct {
	db *gorm.DB
}

// NewPersonRepository - Criar novo repositório de pessoas
func NewPersonRepository(db *gorm.DB) PersonRepository {
	return &personRepository{db: db}
}

// Create - Criar nova pessoa
func (r *personRepository) Create(person *models.Person) error {
	return r.db.Create(person).Error
}

// FindAll - Listar todas as pessoas
func (r *personRepository) FindAll(page, limit int, status string) ([]models.Person, int64, error) {
	var people []models.Person
	var total int64

	query := r.db.Model(&models.Person{})

	if status != "" {
		query = query.Where("status = ?", status)
	}

	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	err = query.Offset(offset).Limit(limit).Order("created_at DESC").Find(&people).Error
	if err != nil {
		return nil, 0, err
	}

	return people, total, nil
}

// FindByID - Buscar pessoa por ID
func (r *personRepository) FindByID(id uuid.UUID) (*models.Person, error) {
	var person models.Person
	err := r.db.First(&person, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &person, nil
}

// FindByEmail - Buscar pessoa por email
func (r *personRepository) FindByEmail(email string) (*models.Person, error) {
	var person models.Person
	err := r.db.Where("email = ?", email).First(&person).Error
	if err != nil {
		return nil, err
	}
	return &person, nil
}

// FindByCPF - Buscar pessoa por CPF
func (r *personRepository) FindByCPF(cpf string) (*models.Person, error) {
	var person models.Person
	err := r.db.Where("cpf = ?", cpf).First(&person).Error
	if err != nil {
		return nil, err
	}
	return &person, nil
}

// Search - Buscar pessoas
func (r *personRepository) Search(query string, page, limit int) ([]models.Person, int64, error) {
	var people []models.Person
	var total int64

	searchQuery := "%" + query + "%"
	whereClause := "first_name ILIKE ? OR last_name ILIKE ? OR email ILIKE ? OR cpf ILIKE ?"

	err := r.db.Model(&models.Person{}).
		Where(whereClause, searchQuery, searchQuery, searchQuery, searchQuery).
		Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	err = r.db.Where(whereClause, searchQuery, searchQuery, searchQuery, searchQuery).
		Offset(offset).Limit(limit).Order("created_at DESC").Find(&people).Error
	if err != nil {
		return nil, 0, err
	}

	return people, total, nil
}

// Update - Atualizar pessoa
func (r *personRepository) Update(person *models.Person) error {
	return r.db.Save(person).Error
}

// Delete - Deletar pessoa
func (r *personRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&models.Person{}, "id = ?", id).Error
}

// GetWithDetails - Buscar pessoa com detalhes
func (r *personRepository) GetWithDetails(id uuid.UUID) (*models.Person, error) {
	var person models.Person
	err := r.db.Preload("Skills.Skill").
		Preload("Experiences").
		Preload("Educations").
		First(&person, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &person, nil
}

// AddSkill - Adicionar habilidade
func (r *personRepository) AddSkill(personID uuid.UUID, skill *models.PersonSkill) error {
	return r.db.Create(skill).Error
}

// RemoveSkill - Remover habilidade
func (r *personRepository) RemoveSkill(personSkillID uuid.UUID) error {
	return r.db.Delete(&models.PersonSkill{}, "id = ?", personSkillID).Error
}

// AddExperience - Adicionar experiência
func (r *personRepository) AddExperience(personID uuid.UUID, experience *models.Experience) error {
	experience.PersonID = personID
	return r.db.Create(experience).Error
}

// UpdateExperience - Atualizar experiência
func (r *personRepository) UpdateExperience(experience *models.Experience) error {
	return r.db.Save(experience).Error
}

// DeleteExperience - Deletar experiência
func (r *personRepository) DeleteExperience(experienceID uuid.UUID) error {
	return r.db.Delete(&models.Experience{}, "id = ?", experienceID).Error
}

// AddEducation - Adicionar educação
func (r *personRepository) AddEducation(personID uuid.UUID, education *models.Education) error {
	education.PersonID = personID
	return r.db.Create(education).Error
}

// UpdateEducation - Atualizar educação
func (r *personRepository) UpdateEducation(education *models.Education) error {
	return r.db.Save(education).Error
}

// DeleteEducation - Deletar educação
func (r *personRepository) DeleteEducation(educationID uuid.UUID) error {
	return r.db.Delete(&models.Education{}, "id = ?", educationID).Error
}