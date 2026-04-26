package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Resume - Modelo de Currículo
type Resume struct {
	ID          uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	PersonID    uuid.UUID      `gorm:"type:uuid;not null;index" json:"person_id"`
	Person      *Person        `gorm:"foreignKey:PersonID" json:"person,omitempty"`
	Title       string         `gorm:"size:255" json:"title"`
	FileName    string         `gorm:"size:255;not null" json:"file_name"`
	FilePath    string         `gorm:"size:500;not null" json:"file_path"`
	FileSize    int64          `gorm:"not null" json:"file_size"` // em bytes
	MimeType    string         `gorm:"size:100" json:"mime_type"`
	ParsedData  *ParsedResumeData `gorm:"type:jsonb" json:"parsed_data,omitempty"`
	IsLinkedIn  bool           `gorm:"default:false" json:"is_linkedin"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

// ParsedResumeData - Dados extraídos do PDF do LinkedIn
type ParsedResumeData struct {
	Name         string              `json:"name,omitempty"`
	Email        string              `json:"email,omitempty"`
	Phone        string              `json:"phone,omitempty"`
	Location     string              `json:"location,omitempty"`
	Summary      string              `json:"summary,omitempty"`
	Skills       []string            `json:"skills,omitempty"`
	Experience  []ExperienceData    `json:"experience,omitempty"`
	Education   []EducationData     `json:"education,omitempty"`
	Certifications []string         `json:"certifications,omitempty"`
	Languages   []string            `json:"languages,omitempty"`
	RawText      string              `json:"raw_text,omitempty"`
}

// ExperienceData - Dados de experiência do currículo
type ExperienceData struct {
	Title       string `json:"title"`
	Company     string `json:"company"`
	Location    string `json:"location,omitempty"`
	StartDate   string `json:"start_date,omitempty"`
	EndDate     string `json:"end_date,omitempty"`
	Description string `json:"description,omitempty"`
}

// EducationData - Dados de educação do currículo
type EducationData struct {
	Institution string `json:"institution"`
	Degree      string `json:"degree,omitempty"`
	Field       string `json:"field,omitempty"`
	StartDate   string `json:"start_date,omitempty"`
	EndDate     string `json:"end_date,omitempty"`
}

// BeforeCreate - Hook do GORM para gerar UUID
func (r *Resume) BeforeCreate(tx *gorm.DB) error {
	if r.ID == uuid.Nil {
		r.ID = uuid.New()
	}
	return nil
}

// ResumeResponse - Resposta formatada para API
type ResumeResponse struct {
	ID          uuid.UUID         `json:"id"`
	PersonID    uuid.UUID         `json:"person_id"`
	Title       string            `json:"title"`
	FileName    string            `json:"file_name"`
	FileSize    int64             `json:"file_size"`
	MimeType    string            `json:"mime_type"`
	ParsedData  *ParsedResumeData `json:"parsed_data,omitempty"`
	IsLinkedIn  bool              `json:"is_linkedin"`
	CreatedAt   time.Time         `json:"created_at"`
}

// ToResumeResponse - Converter para resposta
func (r *Resume) ToResumeResponse() ResumeResponse {
	return ResumeResponse{
		ID:         r.ID,
		PersonID:   r.PersonID,
		Title:      r.Title,
		FileName:   r.FileName,
		FileSize:   r.FileSize,
		MimeType:   r.MimeType,
		ParsedData: r.ParsedData,
		IsLinkedIn: r.IsLinkedIn,
		CreatedAt:  r.CreatedAt,
	}
}

// Application - Modelo de Candidatura
type Application struct {
	ID           uuid.UUID           `gorm:"type:uuid;primaryKey" json:"id"`
	VacancyID    uuid.UUID           `gorm:"type:uuid;not null;index" json:"vacancy_id"`
	Vacancy      *Vacancy           `gorm:"foreignKey:VacancyID" json:"vacancy,omitempty"`
	PersonID     uuid.UUID           `gorm:"type:uuid;not null;index" json:"person_id"`
	Person       *Person            `gorm:"foreignKey:PersonID" json:"person,omitempty"`
	ResumeID     *uuid.UUID         `gorm:"type:uuid" json:"resume_id,omitempty"`
	Resume       *Resume            `gorm:"foreignKey:ResumeID" json:"resume,omitempty"`
	Status       ApplicationStatus  `gorm:"type:varchar(50);default:'pending'" json:"status"` // pending, reviewed, interview, approved, rejected
	CoverLetter  *string            `gorm:"type:text" json:"cover_letter,omitempty"`
	Notes        *string            `gorm:"type:text" json:"notes,omitempty"`
	AppliedAt    time.Time          `json:"applied_at"`
	UpdatedAt    time.Time          `json:"updated_at"`
	DeletedAt    gorm.DeletedAt     `gorm:"index" json:"-"`
}

// ApplicationStatus - Status da candidatura
type ApplicationStatus string

const (
	ApplicationStatusPending  ApplicationStatus = "pending"
	ApplicationStatusReviewed ApplicationStatus = "reviewed"
	ApplicationStatusInterview ApplicationStatus = "interview"
	ApplicationStatusApproved ApplicationStatus = "approved"
	ApplicationStatusRejected ApplicationStatus = "rejected"
)

// BeforeCreate - Hook do GORM para gerar UUID
func (a *Application) BeforeCreate(tx *gorm.DB) error {
	if a.ID == uuid.Nil {
		a.ID = uuid.New()
	}
	return nil
}

// ApplicationResponse - Resposta formatada para API
type ApplicationResponse struct {
	ID          uuid.UUID           `json:"id"`
	VacancyID   uuid.UUID           `json:"vacancy_id"`
	Vacancy     *VacancyResponse    `json:"vacancy,omitempty"`
	PersonID    uuid.UUID           `json:"person_id"`
	Person      *PersonResponse     `json:"person,omitempty"`
	ResumeID    *uuid.UUID         `json:"resume_id,omitempty"`
	Resume      *ResumeResponse    `json:"resume,omitempty"`
	Status      ApplicationStatus  `json:"status"`
	CoverLetter *string            `json:"cover_letter,omitempty"`
	Notes       *string            `json:"notes,omitempty"`
	AppliedAt   time.Time          `json:"applied_at"`
	UpdatedAt   time.Time          `json:"updated_at"`
}

// ToApplicationResponse - Converter para resposta
func (a *Application) ToApplicationResponse() ApplicationResponse {
	var vacancyResp *VacancyResponse
	if a.Vacancy != nil {
		v := a.Vacancy.ToVacancyResponse()
		vacancyResp = &v
	}

	var personResp *PersonResponse
	if a.Person != nil {
		p := a.Person.ToPersonResponse()
		personResp = &p
	}

	var resumeResp *ResumeResponse
	if a.Resume != nil {
		r := a.Resume.ToResumeResponse()
		resumeResp = &r
	}

	return ApplicationResponse{
		ID:           a.ID,
		VacancyID:    a.VacancyID,
		Vacancy:      vacancyResp,
		PersonID:     a.PersonID,
		Person:       personResp,
		ResumeID:     a.ResumeID,
		Resume:       resumeResp,
		Status:       a.Status,
		CoverLetter:  a.CoverLetter,
		Notes:        a.Notes,
		AppliedAt:    a.AppliedAt,
		UpdatedAt:    a.UpdatedAt,
	}
}

// CreateApplicationRequest - Request para criar candidatura
type CreateApplicationRequest struct {
	VacancyID    uuid.UUID `json:"vacancy_id" binding:"required"`
	PersonID     uuid.UUID `json:"person_id" binding:"required"`
	ResumeID     *uuid.UUID `json:"resume_id"`
	CoverLetter  *string   `json:"cover_letter"`
}

// UpdateApplicationStatusRequest - Request para atualizar status
type UpdateApplicationStatusRequest struct {
	Status ApplicationStatus `json:"status" binding:"required"`
	Notes  *string          `json:"notes"`
}

// Pagination - Dados de paginação
type Pagination struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
}

// PaginatedResponse - Resposta paginada
type PaginatedResponse struct {
	Data       interface{} `json:"data"`
	Pagination Pagination  `json:"pagination"`
}