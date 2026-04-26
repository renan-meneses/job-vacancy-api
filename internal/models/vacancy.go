package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Vacancy - Modelo de Vaga de Emprego
type Vacancy struct {
	ID          uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	Title       string         `gorm:"size:255;not null" json:"title"`
	Description string         `gorm:"type:text" json:"description"`
	Company     string         `gorm:"size:255;not null" json:"company"`
	Location    string         `gorm:"size:255" json:"location"`
	Salary      *float64       `gorm:"type:decimal(10,2)" json:"salary,omitempty"`
	JobType     JobType        `gorm:"type:varchar(50)" json:"job_type"` // CLT, PJ, Estágio, Temporário
	WorkModel   WorkModel      `gorm:"type:varchar(50)" json:"work_model"` // Remoto, Híbrido, Presencial
	Requirements string        `gorm:"type:text" json:"requirements"`
	Benefits    string         `gorm:"type:text" json:"benefits"`
	Status      VacancyStatus  `gorm:"type:varchar(50);default:'open'" json:"status"` // open, closed, filled
	ExpiresAt   *time.Time     `json:"expires_at,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
	Applications []Application `gorm:"foreignKey:VacancyID" json:"-"`
}

// JobType - Tipo de contratação
type JobType string

const (
	JobTypeCLT        JobType = "CLT"
	JobTypePJ          JobType = "PJ"
	JobTypeInternship  JobType = "Estágio"
	JobTypeTemporary   JobType = "Temporário"
)

// WorkModel - Modelo de trabalho
type WorkModel string

const (
	WorkModelRemote   WorkModel = "Remoto"
	WorkModelHybrid   WorkModel = "Híbrido"
	WorkModelOnSite   WorkModel = "Presencial"
)

// VacancyStatus - Status da vaga
type VacancyStatus string

const (
	VacancyStatusOpen   VacancyStatus = "open"
	VacancyStatusClosed VacancyStatus = "closed"
	VacancyStatusFilled VacancyStatus = "filled"
)

// BeforeCreate - Hook do GORM para gerar UUID
func (v *Vacancy) BeforeCreate(tx *gorm.DB) error {
	if v.ID == uuid.Nil {
		v.ID = uuid.New()
	}
	return nil
}

// VacancyResponse - Resposta formatada para API
type VacancyResponse struct {
	ID          uuid.UUID      `json:"id"`
	Title       string         `json:"title"`
	Description string         `json:"description"`
	Company     string         `json:"company"`
	Location    string         `json:"location"`
	Salary      *float64       `json:"salary,omitempty"`
	JobType     JobType        `json:"job_type"`
	WorkModel   WorkModel      `json:"work_model"`
	Requirements string       `json:"requirements"`
	Benefits    string         `json:"benefits"`
	Status      VacancyStatus  `json:"status"`
	ExpiresAt   *time.Time     `json:"expires_at,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
}

// CreateVacancyRequest - Request para criar vaga
type CreateVacancyRequest struct {
	Title        string        `json:"title" binding:"required"`
	Description  string        `json:"description"`
	Company      string        `json:"company" binding:"required"`
	Location     string        `json:"location"`
	Salary       *float64      `json:"salary"`
	JobType      JobType       `json:"job_type"`
	WorkModel    WorkModel     `json:"work_model"`
	Requirements string        `json:"requirements"`
	Benefits     string        `json:"benefits"`
	ExpiresAt    *time.Time    `json:"expires_at"`
}

// UpdateVacancyRequest - Request para atualizar vaga
type UpdateVacancyRequest struct {
	Title        *string        `json:"title"`
	Description  *string        `json:"description"`
	Company      *string        `json:"company"`
	Location     *string        `json:"location"`
	Salary       *float64       `json:"salary"`
	JobType      *JobType       `json:"job_type"`
	WorkModel    *WorkModel     `json:"work_model"`
	Requirements *string        `json:"requirements"`
	Benefits     *string        `json:"benefits"`
	Status       *VacancyStatus `json:"status"`
	ExpiresAt    *time.Time     `json:"expires_at"`
}

// ToVacancyResponse - Converter para resposta
func (v *Vacancy) ToVacancyResponse() VacancyResponse {
	return VacancyResponse{
		ID:           v.ID,
		Title:        v.Title,
		Description:  v.Description,
		Company:      v.Company,
		Location:     v.Location,
		Salary:       v.Salary,
		JobType:      v.JobType,
		WorkModel:    v.WorkModel,
		Requirements: v.Requirements,
		Benefits:     v.Benefits,
		Status:       v.Status,
		ExpiresAt:    v.ExpiresAt,
		CreatedAt:    v.CreatedAt,
		UpdatedAt:    v.UpdatedAt,
	}
}