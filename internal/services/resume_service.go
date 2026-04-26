package services

import (
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"job-vacancy-api/internal/models"
	"job-vacancy-api/internal/repository"

	"github.com/google/uuid"
)

// ResumeService - Serviço de currículos
type ResumeService interface {
	Create(personID uuid.UUID, file *multipart.FileHeader) (*models.Resume, error)
	GetAll(page, limit int, personID string) ([]models.Resume, int64, models.Pagination, error)
	GetByID(id uuid.UUID) (*models.Resume, error)
	GetByPersonID(personID uuid.UUID) ([]models.Resume, error)
	Delete(id uuid.UUID) error
	ParseLinkedInPDF(file *multipart.FileHeader) (*models.ParsedResumeData, error)
	SaveResumeData(id uuid.UUID, data *models.ParsedResumeData) error
}

// ApplicationService - Serviço de candidaturas
type ApplicationService interface {
	Create(req *models.CreateApplicationRequest) (*models.Application, error)
	GetAll(page, limit int, vacancyID, personID, status string) ([]models.Application, int64, models.Pagination, error)
	GetByID(id uuid.UUID) (*models.Application, error)
	UpdateStatus(id uuid.UUID, req *models.UpdateApplicationStatusRequest) (*models.Application, error)
	Delete(id uuid.UUID) error
}

type resumeService struct {
	repo      repository.ResumeRepository
	personRepo repository.PersonRepository
	uploadDir string
}

type applicationService struct {
	repo repository.ApplicationRepository
}

// NewResumeService - Criar novo serviço de currículos
func NewResumeService(repo repository.ResumeRepository, personRepo repository.PersonRepository, uploadDir string) ResumeService {
	return &resumeService{
		repo:      repo,
		personRepo: personRepo,
		uploadDir: uploadDir,
	}
}

// NewApplicationService - Criar novo serviço de candidaturas
func NewApplicationService(repo repository.ApplicationRepository) ApplicationService {
	return &applicationService{repo: repo}
}

// Create - Criar novo currículo
func (s *resumeService) Create(personID uuid.UUID, file *multipart.FileHeader) (*models.Resume, error) {
	// Verificar se pessoa existe
	_, err := s.personRepo.FindByID(personID)
	if err != nil {
		return nil, errors.New("pessoa não encontrada")
	}

	// Abrir arquivo
	src, err := file.Open()
	if err != nil {
		return nil, errors.New("erro ao abrir arquivo")
	}
	defer src.Close()

	// Verificar tipo MIME
	contentType := file.Header.Get("Content-Type")
	if !strings.HasPrefix(contentType, "application/pdf") {
		return nil, errors.New("apenas arquivos PDF são permitidos")
	}

	// Gerar nome único para arquivo
	ext := filepath.Ext(file.Filename)
	newFileName := fmt.Sprintf("%s%s", uuid.New().String(), ext)
	
	// Criar diretório se não existir
	uploadPath := filepath.Join(s.uploadDir, "cvs", personID.String())
	if err := os.MkdirAll(uploadPath, 0755); err != nil {
		return nil, errors.New("erro ao criar diretório de upload")
	}

	// Salvar arquivo
	dstPath := filepath.Join(uploadPath, newFileName)
	dst, err := os.Create(dstPath)
	if err != nil {
		return nil, errors.New("erro ao criar arquivo")
	}
	defer dst.Close()

	if _, err := io.Copy(dst, src); err != nil {
		return nil, errors.New("erro ao copiar arquivo")
	}

	// Criar registro no banco
	resume := &models.Resume{
		PersonID:  personID,
		Title:     file.Filename,
		FileName:  file.Filename,
		FilePath:  dstPath,
		FileSize:  file.Size,
		MimeType:  contentType,
		IsLinkedIn: false,
	}

	err = s.repo.Create(resume)
	if err != nil {
		// Limpar arquivo em caso de erro
		os.Remove(dstPath)
		return nil, err
	}

	return resume, nil
}

// GetAll - Listar currículos
func (s *resumeService) GetAll(page, limit int, personID string) ([]models.Resume, int64, models.Pagination, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	resumes, total, err := s.repo.FindAll(page, limit, personID)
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

	return resumes, total, pagination, nil
}

// GetByID - Buscar currículo por ID
func (s *resumeService) GetByID(id uuid.UUID) (*models.Resume, error) {
	return s.repo.FindByID(id)
}

// GetByPersonID - Buscar currículos por pessoa
func (s *resumeService) GetByPersonID(personID uuid.UUID) ([]models.Resume, error) {
	return s.repo.FindByPersonID(personID)
}

// Delete - Deletar currículo
func (s *resumeService) Delete(id uuid.UUID) error {
	resume, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}

	// Deletar arquivo físico
	if err := os.Remove(resume.FilePath); err != nil {
		// Não retorna erro, apenas loga
		fmt.Printf("Aviso: não foi possível deletar arquivo físico: %v\n", err)
	}

	return s.repo.Delete(id)
}

// ParseLinkedInPDF - Parse de PDF do LinkedIn
// Esta função extrai texto do PDF e tenta identificar informações do perfil
func (s *resumeService) ParseLinkedInPDF(file *multipart.FileHeader) (*models.ParsedResumeData, error) {
	src, err := file.Open()
	if err != nil {
		return nil, errors.New("erro ao abrir arquivo")
	}
	defer src.Close()

	// Ler conteúdo do PDF
	content, err := io.ReadAll(src)
	if err != nil {
		return nil, errors.New("erro ao ler arquivo")
	}

	// Extrair texto do PDF
	text := extractTextFromPDF(content)
	
	// Parsear dados do LinkedIn
	data := s.parseLinkedInText(text)

	return data, nil
}

// extractTextFromPDF - Extrai texto simples de um PDF
// Nota: Em produção, considere usar uma biblioteca como pdfcpu ou similar
func extractTextFromPDF(content []byte) string {
	// Procurar streams de texto no PDF
	var text strings.Builder
	
	// Regex para encontrar texto entre parênteses (common in PDF)
	re := regexp.MustCompile(`\(([^)]+)\)`)
	matches := re.FindAllSubmatch(content, -1)
	
	for _, match := range matches {
		if len(match) > 1 {
			text.WriteString(string(match[1]))
			text.WriteString(" ")
		}
	}

	// Procurar texto em formato hexadecimal
	hexRe := regexp.MustCompile(`<([0-9A-Fa-f\s]+)>`)
	hexMatches := hexRe.FindAllSubmatch(content, -1)
	for _, match := range hexMatches {
		if len(match) > 1 {
			text.WriteString(string(match[1]))
			text.WriteString(" ")
		}
	}

	return text.String()
}

// parseLinkedInText - Extrai informações estruturadas do texto
func (s *resumeService) parseLinkedInText(text string) *models.ParsedResumeData {
	data := &models.ParsedResumeData{
		RawText: text,
	}

	// Extrair email
	emailRe := regexp.MustCompile(`[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}`)
	if match := emailRe.FindString(text); match != "" {
		data.Email = match
	}

	// Extrair telefone
	phoneRe := regexp.MustCompile(`[\+]?[0-9]{1,3}[\s.-]?\(?[0-9]{2}\)?[\s.-]?[0-9]{4,5}[\s.-]?[0-9]{4}`)
	if match := phoneRe.FindString(text); match != "" {
		data.Phone = match
	}

	// Extrair nome (primeira linha geralmente)
	lines := strings.Split(text, "\n")
	if len(lines) > 0 {
		firstLine := strings.TrimSpace(lines[0])
		if len(firstLine) > 0 && len(firstLine) < 100 {
			data.Name = firstLine
		}
	}

	// Extrair LinkedIn URL
	linkedinRe := regexp.MustCompile(`linkedin\.com/in/[a-zA-Z0-9_-]+`)
	if match := linkedinRe.FindString(text); match != "" {
		data.Summary = "LinkedIn Profile: " + match
	}

	// Extrair habilidades (palavras-chave comuns)
	skillPatterns := []string{
		"Python", "Java", "JavaScript", "Go", "Rust", "C\\+\\+", "C#",
		"React", "Angular", "Vue", "Node.js", "Django", "Flask", "Spring",
		"MySQL", "PostgreSQL", "MongoDB", "Redis", "Docker", "Kubernetes",
		"AWS", "Azure", "GCP", "Git", "Linux", "Agile", "Scrum",
		"Machine Learning", "Data Science", "Artificial Intelligence",
	}

	for _, pattern := range skillPatterns {
		re := regexp.MustCompile(`(?i)` + pattern)
		if re.MatchString(text) {
			data.Skills = append(data.Skills, pattern)
		}
	}

	// Extrair experiências (padrão comum: Cargo na Empresa)
	expRe := regexp.MustCompile(`(?i)(?:(?:senior|junior|pleno|lead|architect|manager|director|head)\s+)?([a-zA-Z\s]+)\s+(?:at|@|,)\s+([a-zA-Z0-9\s]+)`)
	expMatches := expRe.FindAllStringSubmatch(text, -1)
	for _, match := range expMatches {
		if len(match) > 2 {
			data.Experience = append(data.Experience, models.ExperienceData{
				Title:   strings.TrimSpace(match[1]),
				Company: strings.TrimSpace(match[2]),
			})
		}
	}

	// Extrair educação (padrão comum: Grau em Instituição)
	eduRe := regexp.MustCompile(`(?i)(?:bacharelado|mestrado|doutorado|pos-graduacao|especializacao)\s+(?:em\s+)?([a-zA-Z\s]+)?\s*(?:at|@|,|\.|\\n)\s*([a-zA-Z0-9\s]+)`)
	eduMatches := eduRe.FindAllStringSubmatch(text, -1)
	for _, match := range eduMatches {
		if len(match) > 2 {
			data.Education = append(data.Education, models.EducationData{
				Degree:      strings.TrimSpace(match[1]),
				Institution: strings.TrimSpace(match[2]),
			})
		}
	}

	// Extrair certificações
	certRe := regexp.MustCompile(`(?i)(?:certified?|certification|cert)\s*:?\s*([a-zA-Z0-9\s]+)`)
	certMatches := certRe.FindAllStringSubmatch(text, -1)
	for _, match := range certMatches {
		if len(match) > 1 {
			data.Certifications = append(data.Certifications, strings.TrimSpace(match[1]))
		}
	}

	// Extrair idiomas
	langRe := regexp.MustCompile(`(?i)(portuguese|english|spanish|french|german|chinese|japanese|italian|english|mandarin)\s*(?:fluent|native|advanced|intermediate|basic)?`)
	langMatches := langRe.FindAllString(text, -1)
	for _, match := range langMatches {
		data.Languages = append(data.Languages, strings.Title(strings.ToLower(match)))
	}

	return data
}

// SaveResumeData - Salvar dados parseados no currículo
func (s *resumeService) SaveResumeData(id uuid.UUID, data *models.ParsedResumeData) error {
	resume, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}

	resume.ParsedData = data
	resume.IsLinkedIn = true
	resume.Title = "LinkedIn Profile - " + data.Name

	return s.repo.Update(resume)
}

// ==================== Application Service ====================

// Create - Criar nova candidatura
func (s *applicationService) Create(req *models.CreateApplicationRequest) (*models.Application, error) {
	application := &models.Application{
		VacancyID:   req.VacancyID,
		PersonID:    req.PersonID,
		ResumeID:    req.ResumeID,
		CoverLetter: req.CoverLetter,
		Status:      models.ApplicationStatusPending,
	}

	err := s.repo.Create(application)
	if err != nil {
		return nil, err
	}

	return application, nil
}

// GetAll - Listar candidaturas
func (s *applicationService) GetAll(page, limit int, vacancyID, personID, status string) ([]models.Application, int64, models.Pagination, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	applications, total, err := s.repo.FindAll(page, limit, vacancyID, personID, status)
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

	return applications, total, pagination, nil
}

// GetByID - Buscar candidatura por ID
func (s *applicationService) GetByID(id uuid.UUID) (*models.Application, error) {
	return s.repo.FindByID(id)
}

// UpdateStatus - Atualizar status da candidatura
func (s *applicationService) UpdateStatus(id uuid.UUID, req *models.UpdateApplicationStatusRequest) (*models.Application, error) {
	err := s.repo.UpdateStatus(id, req.Status, req.Notes)
	if err != nil {
		return nil, err
	}

	return s.repo.FindByID(id)
}

// Delete - Deletar candidatura
func (s *applicationService) Delete(id uuid.UUID) error {
	return s.repo.Delete(id)
}