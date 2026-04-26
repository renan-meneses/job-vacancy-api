package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Person - Modelo de Pessoa/Candidato
type Person struct {
	ID           uuid.UUID       `gorm:"type:uuid;primaryKey" json:"id"`
	FirstName    string          `gorm:"size:100;not null" json:"first_name"`
	LastName     string          `gorm:"size:100;not null" json:"last_name"`
	Email        string          `gorm:"size:255;uniqueIndex;not null" json:"email"`
	Phone        *string         `gorm:"size:20" json:"phone,omitempty"`
	CPF          *string         `gorm:"size:14;uniqueIndex" json:"cpf,omitempty"`
	DateOfBirth  *time.Time      `json:"date_of_birth,omitempty"`
	LinkedInURL  *string         `gorm:"size:500" json:"linkedin_url,omitempty"`
	GitHubURL    *string         `gorm:"size:500" json:"github_url,omitempty"`
	PortfolioURL *string         `gorm:"size:500" json:"portfolio_url,omitempty"`
	City         *string         `gorm:"size:100" json:"city,omitempty"`
	State        *string         `gorm:"size:2" json:"state,omitempty"`
	Country      *string         `gorm:"size:100;default:'Brasil'" json:"country,omitempty"`
	Bio          *string         `gorm:"type:text" json:"bio,omitempty"`
	Summary      *string         `gorm:"type:text" json:"summary,omitempty"`
	Status       PersonStatus    `gorm:"type:varchar(50);default:'active'" json:"status"` // active, inactive, employed
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`
	DeletedAt    gorm.DeletedAt  `gorm:"index" json:"-"`
	Resumes      []Resume        `gorm:"foreignKey:PersonID" json:"-"`
	Applications []Application   `gorm:"foreignKey:PersonID" json:"-"`
	Skills       []PersonSkill   `gorm:"foreignKey:PersonID" json:"-"`
	Experiences  []Experience    `gorm:"foreignKey:PersonID" json:"-"`
	Educations   []Education     `gorm:"foreignKey:PersonID" json:"-"`
}

// PersonStatus - Status da pessoa
type PersonStatus string

const (
	PersonStatusActive   PersonStatus = "active"
	PersonStatusInactive PersonStatus = "inactive"
	PersonStatusEmployed PersonStatus = "employed"
)

// BeforeCreate - Hook do GORM para gerar UUID
func (p *Person) BeforeCreate(tx *gorm.DB) error {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	return nil
}

// PersonResponse - Resposta formatada para API
type PersonResponse struct {
	ID           uuid.UUID      `json:"id"`
	FirstName    string         `json:"first_name"`
	LastName     string         `json:"last_name"`
	FullName     string         `json:"full_name"`
	Email        string         `json:"email"`
	Phone        *string        `json:"phone,omitempty"`
	CPF          *string        `json:"cpf,omitempty"`
	DateOfBirth  *time.Time     `json:"date_of_birth,omitempty"`
	LinkedInURL  *string        `json:"linkedin_url,omitempty"`
	GitHubURL    *string        `json:"github_url,omitempty"`
	PortfolioURL *string        `json:"portfolio_url,omitempty"`
	City         *string        `json:"city,omitempty"`
	State        *string        `json:"state,omitempty"`
	Country      *string        `json:"country,omitempty"`
	Bio          *string        `json:"bio,omitempty"`
	Summary      *string        `json:"summary,omitempty"`
	Status       PersonStatus   `json:"status"`
	Skills       []SkillResponse     `json:"skills,omitempty"`
	Experiences  []ExperienceResponse `json:"experiences,omitempty"`
	Educations   []EducationResponse `json:"educations,omitempty"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
}

// CreatePersonRequest - Request para criar pessoa
type CreatePersonRequest struct {
	FirstName    string     `json:"first_name" binding:"required"`
	LastName     string     `json:"last_name" binding:"required"`
	Email        string     `json:"email" binding:"required,email"`
	Phone        *string    `json:"phone"`
	CPF          *string    `json:"cpf"`
	DateOfBirth  *time.Time `json:"date_of_birth"`
	LinkedInURL  *string    `json:"linkedin_url"`
	GitHubURL    *string    `json:"github_url"`
	PortfolioURL *string    `json:"portfolio_url"`
	City         *string    `json:"city"`
	State        *string    `json:"state"`
	Country      *string    `json:"country"`
	Bio          *string    `json:"bio"`
	Summary      *string    `json:"summary"`
}

// UpdatePersonRequest - Request para atualizar pessoa
type UpdatePersonRequest struct {
	FirstName    *string     `json:"first_name"`
	LastName     *string     `json:"last_name"`
	Email        *string     `json:"email"`
	Phone        *string     `json:"phone"`
	CPF          *string     `json:"cpf"`
	DateOfBirth  *time.Time  `json:"date_of_birth"`
	LinkedInURL  *string     `json:"linkedin_url"`
	GitHubURL    *string     `json:"github_url"`
	PortfolioURL *string     `json:"portfolio_url"`
	City         *string     `json:"city"`
	State        *string     `json:"state"`
	Country      *string     `json:"country"`
	Bio          *string     `json:"bio"`
	Summary      *string     `json:"summary"`
	Status       *PersonStatus `json:"status"`
}

// ToPersonResponse - Converter para resposta
func (p *Person) ToPersonResponse() PersonResponse {
	return PersonResponse{
		ID:           p.ID,
		FirstName:    p.FirstName,
		LastName:     p.LastName,
		FullName:     p.FirstName + " " + p.LastName,
		Email:        p.Email,
		Phone:        p.Phone,
		CPF:          p.CPF,
		DateOfBirth:  p.DateOfBirth,
		LinkedInURL:  p.LinkedInURL,
		GitHubURL:    p.GitHubURL,
		PortfolioURL: p.PortfolioURL,
		City:         p.City,
		State:        p.State,
		Country:      p.Country,
		Bio:          p.Bio,
		Summary:      p.Summary,
		Status:       p.Status,
		Skills:       convertSkills(p.Skills),
		Experiences:  convertExperiences(p.Experiences),
		Educations:   convertEducations(p.Educations),
		CreatedAt:    p.CreatedAt,
		UpdatedAt:    p.UpdatedAt,
	}
}

// Skill - Modelo de Habilidade
type Skill struct {
	ID         uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	Name       string        `gorm:"size:100;not null" json:"name"`
	Category   *string       `gorm:"size:50" json:"category,omitempty"` // technical, soft, language
	Level      *string       `gorm:"size:50" json:"level,omitempty"` // beginner, intermediate, advanced, expert
	CreatedAt  time.Time     `json:"created_at"`
}

func (s *Skill) BeforeCreate(tx *gorm.DB) error {
	if s.ID == uuid.Nil {
		s.ID = uuid.New()
	}
	return nil
}

// PersonSkill - Relacionamento pessoa-habilidade
type PersonSkill struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	PersonID  uuid.UUID `gorm:"type:uuid;not null;index" json:"person_id"`
	SkillID   uuid.UUID `gorm:"type:uuid;not null" json:"skill_id"`
	Skill     Skill     `gorm:"foreignKey:SkillID" json:"skill,omitempty"`
	Level     *string   `gorm:"size:50" json:"level,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

func (ps *PersonSkill) BeforeCreate(tx *gorm.DB) error {
	if ps.ID == uuid.Nil {
		ps.ID = uuid.New()
	}
	return nil
}

type SkillResponse struct {
	ID       uuid.UUID `json:"id"`
	Name     string    `json:"name"`
	Category *string   `json:"category,omitempty"`
	Level    *string   `json:"level,omitempty"`
}

func convertSkills(skills []PersonSkill) []SkillResponse {
	result := make([]SkillResponse, len(skills))
	for i, s := range skills {
		result[i] = SkillResponse{
			ID:       s.Skill.ID,
			Name:     s.Skill.Name,
			Category: s.Skill.Category,
			Level:    s.Level,
		}
	}
	return result
}

// Experience - Modelo de Experiência Profissional
type Experience struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	PersonID    uuid.UUID `gorm:"type:uuid;not null;index" json:"person_id"`
	Title       string    `gorm:"size:100;not null" json:"title"`
	Company     string    `gorm:"size:100;not null" json:"company"`
	Location    *string   `gorm:"size:100" json:"location,omitempty"`
	StartDate   time.Time `json:"start_date"`
	EndDate     *time.Time `json:"end_date,omitempty"`
	IsCurrent   bool      `gorm:"default:false" json:"is_current"`
	Description *string   `gorm:"type:text" json:"description,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (e *Experience) BeforeCreate(tx *gorm.DB) error {
	if e.ID == uuid.Nil {
		e.ID = uuid.New()
	}
	return nil
}

type ExperienceResponse struct {
	ID          uuid.UUID  `json:"id"`
	Title       string     `json:"title"`
	Company     string     `json:"company"`
	Location    *string    `json:"location,omitempty"`
	StartDate   time.Time  `json:"start_date"`
	EndDate     *time.Time `json:"end_date,omitempty"`
	IsCurrent   bool      `json:"is_current"`
	Description *string    `json:"description,omitempty"`
}

func convertExperiences(experiences []Experience) []ExperienceResponse {
	result := make([]ExperienceResponse, len(experiences))
	for i, e := range experiences {
		result[i] = ExperienceResponse{
			ID:          e.ID,
			Title:       e.Title,
			Company:     e.Company,
			Location:    e.Location,
			StartDate:   e.StartDate,
			EndDate:     e.EndDate,
			IsCurrent:   e.IsCurrent,
			Description: e.Description,
		}
	}
	return result
}

// Education - Modelo de Educação
type Education struct {
	ID          uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	PersonID    uuid.UUID  `gorm:"type:uuid;not null;index" json:"person_id"`
	Institution string     `gorm:"size:100;not null" json:"institution"`
	Degree      string     `gorm:"size:100" json:"degree,omitempty"` // Bacharelado, Mestrado, Doutorado, etc.
	Field       *string    `gorm:"size:100" json:"field,omitempty"` // Área de estudo
	StartDate   time.Time  `json:"start_date"`
	EndDate     *time.Time `json:"end_date,omitempty"`
	IsCurrent   bool       `gorm:"default:false" json:"is_current"`
	Description *string    `gorm:"type:text" json:"description,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

func (e *Education) BeforeCreate(tx *gorm.DB) error {
	if e.ID == uuid.Nil {
		e.ID = uuid.New()
	}
	return nil
}

type EducationResponse struct {
	ID          uuid.UUID  `json:"id"`
	Institution string     `json:"institution"`
	Degree      string     `json:"degree,omitempty"`
	Field       *string    `json:"field,omitempty"`
	StartDate   time.Time  `json:"start_date"`
	EndDate     *time.Time `json:"end_date,omitempty"`
	IsCurrent   bool       `json:"is_current"`
	Description *string    `json:"description,omitempty"`
}

func convertEducations(educations []Education) []EducationResponse {
	result := make([]EducationResponse, len(educations))
	for i, e := range educations {
		result[i] = EducationResponse{
			ID:          e.ID,
			Institution: e.Institution,
			Degree:      e.Degree,
			Field:       e.Field,
			StartDate:   e.StartDate,
			EndDate:     e.EndDate,
			IsCurrent:   e.IsCurrent,
			Description: e.Description,
		}
	}
	return result
}

// AddSkillRequest - Request para adicionar habilidade
type AddSkillRequest struct {
	Name     string  `json:"name" binding:"required"`
	Category *string `json:"category"`
	Level    *string `json:"level"`
}

// AddExperienceRequest - Request para adicionar experiência
type AddExperienceRequest struct {
	Title       string     `json:"title" binding:"required"`
	Company     string     `json:"company" binding:"required"`
	Location    *string    `json:"location"`
	StartDate   time.Time  `json:"start_date" binding:"required"`
	EndDate     *time.Time `json:"end_date"`
	IsCurrent   bool       `json:"is_current"`
	Description *string    `json:"description"`
}

// AddEducationRequest - Request para adicionar educação
type AddEducationRequest struct {
	Institution string     `json:"institution" binding:"required"`
	Degree      string     `json:"degree"`
	Field       *string    `json:"field"`
	StartDate   time.Time  `json:"start_date" binding:"required"`
	EndDate     *time.Time `json:"end_date"`
	IsCurrent   bool       `json:"is_current"`
	Description *string    `json:"description"`
}