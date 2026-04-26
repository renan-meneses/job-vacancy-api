package handlers

import (
	"net/http"
	"strconv"

	"job-vacancy-api/internal/models"
	"job-vacancy-api/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// ResumeHandler - Handler de currículos
type ResumeHandler struct {
	service services.ResumeService
}

// ApplicationHandler - Handler de candidaturas
type ApplicationHandler struct {
	service services.ApplicationService
}

// NewResumeHandler - Criar novo handler
func NewResumeHandler(service services.ResumeService) *ResumeHandler {
	return &ResumeHandler{service: service}
}

// NewApplicationHandler - Criar novo handler
func NewApplicationHandler(service services.ApplicationService) *ApplicationHandler {
	return &ApplicationHandler{service: service}
}

// ==================== Resume Handlers ====================

// Create godoc
// @Summary Upload de currículo
// @Description Faz upload de um currículo PDF para uma pessoa
// @Tags Currículos
// @Accept multipart/form-data
// @Produce json
// @Param person_id path string true "ID da pessoa"
// @Param file formData file true "Arquivo PDF do currículo"
// @Success 201 {object} models.ResumeResponse
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/resumes [post]
func (h *ResumeHandler) Create(c *gin.Context) {
	personIDStr := c.PostForm("person_id")
	if personIDStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "person_id é obrigatório"})
		return
	}

	personID, err := uuid.Parse(personIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID de pessoa inválido"})
		return
	}

	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "arquivo é obrigatório"})
		return
	}

	resume, err := h.service.Create(personID, file)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, resume.ToResumeResponse())
}

// GetAll godoc
// @Summary Listar currículos
// @Description Lista todos os currículos com paginação
// @Tags Currículos
// @Accept json
// @Produce json
// @Param page query int false "Número da página"
// @Param limit query int false "Limite de itens por página"
// @Param person_id query string false "Filtrar por pessoa"
// @Success 200 {object} models.PaginatedResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/resumes [get]
func (h *ResumeHandler) GetAll(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	personID := c.Query("person_id")

	resumes, total, pagination, err := h.service.GetAll(page, limit, personID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	responses := make([]models.ResumeResponse, len(resumes))
	for i, r := range resumes {
		responses[i] = r.ToResumeResponse()
	}

	c.JSON(http.StatusOK, models.PaginatedResponse{
		Data:       responses,
		Pagination: pagination,
	})
}

// GetByID godoc
// @Summary Buscar currículo por ID
// @Description Busca um currículo pelo seu ID
// @Tags Currículos
// @Accept json
// @Produce json
// @Param id path string true "ID do currículo"
// @Success 200 {object} models.ResumeResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/resumes/{id} [get]
func (h *ResumeHandler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	resume, err := h.service.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Currículo não encontrado"})
		return
	}

	c.JSON(http.StatusOK, resume.ToResumeResponse())
}

// GetByPersonID godoc
// @Summary Buscar currículos por pessoa
// @Description Lista todos os currículos de uma pessoa
// @Tags Currículos
// @Accept json
// @Produce json
// @Param person_id path string true "ID da pessoa"
// @Success 200 {object} []models.ResumeResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/people/{person_id}/resumes [get]
func (h *ResumeHandler) GetByPersonID(c *gin.Context) {
	personID, err := uuid.Parse(c.Param("person_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	resumes, err := h.service.GetByPersonID(personID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	responses := make([]models.ResumeResponse, len(resumes))
	for i, r := range resumes {
		responses[i] = r.ToResumeResponse()
	}

	c.JSON(http.StatusOK, responses)
}

// Delete godoc
// @Summary Deletar currículo
// @Description Remove um currículo existente
// @Tags Currículos
// @Accept json
// @Produce json
// @Param id path string true "ID do currículo"
// @Success 204 "No Content"
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/resumes/{id} [delete]
func (h *ResumeHandler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	err = h.service.Delete(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusNoContent, nil)
}

// ParseLinkedIn godoc
// @Summary Parsear PDF do LinkedIn
// @Description Extrai informações de um PDF do LinkedIn e retorna dados estruturados
// @Tags Currículos
// @Accept multipart/form-data
// @Produce json
// @Param file formData file true "Arquivo PDF do LinkedIn"
// @Success 200 {object} models.ParsedResumeData
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/resumes/parse-linkedin [post]
func (h *ResumeHandler) ParseLinkedIn(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "arquivo é obrigatório"})
		return
	}

	data, err := h.service.ParseLinkedInPDF(file)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, data)
}

// SaveResumeData godoc
// @Summary Salvar dados parseados
// @Description Salva os dados extraídos de um PDF no currículo
// @Tags Currículos
// @Accept json
// @Produce json
// @Param id path string true "ID do currículo"
// @Param data body models.ParsedResumeData true "Dados extraídos"
// @Success 200 {object} models.ResumeResponse
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/resumes/{id}/parsed-data [put]
func (h *ResumeHandler) SaveResumeData(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	var data models.ParsedResumeData
	if err := c.ShouldBindJSON(&data); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = h.service.SaveResumeData(id, &data)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	resume, _ := h.service.GetByID(id)
	c.JSON(http.StatusOK, resume.ToResumeResponse())
}

// ==================== Application Handlers ====================

// Create godoc
// @Summary Criar candidatura
// @Description Cria uma nova candidatura a uma vaga
// @Tags Candidaturas
// @Accept json
// @Produce json
// @Param application body models.CreateApplicationRequest true "Dados da candidatura"
// @Success 201 {object} models.ApplicationResponse
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/applications [post]
func (h *ApplicationHandler) Create(c *gin.Context) {
	var req models.CreateApplicationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	application, err := h.service.Create(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, application.ToApplicationResponse())
}

// GetAll godoc
// @Summary Listar candidaturas
// @Description Lista todas as candidaturas com paginação
// @Tags Candidaturas
// @Accept json
// @Produce json
// @Param page query int false "Número da página"
// @Param limit query int false "Limite de itens por página"
// @Param vacancy_id query string false "Filtrar por vaga"
// @Param person_id query string false "Filtrar por pessoa"
// @Param status query string false "Filtrar por status"
// @Success 200 {object} models.PaginatedResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/applications [get]
func (h *ApplicationHandler) GetAll(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	vacancyID := c.Query("vacancy_id")
	personID := c.Query("person_id")
	status := c.Query("status")

	applications, total, pagination, err := h.service.GetAll(page, limit, vacancyID, personID, status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	responses := make([]models.ApplicationResponse, len(applications))
	for i, a := range applications {
		responses[i] = a.ToApplicationResponse()
	}

	c.JSON(http.StatusOK, models.PaginatedResponse{
		Data:       responses,
		Pagination: pagination,
	})
}

// GetByID godoc
// @Summary Buscar candidatura por ID
// @Description Busca uma candidatura pelo seu ID
// @Tags Candidaturas
// @Accept json
// @Produce json
// @Param id path string true "ID da candidatura"
// @Success 200 {object} models.ApplicationResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/applications/{id} [get]
func (h *ApplicationHandler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	application, err := h.service.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Candidatura não encontrada"})
		return
	}

	c.JSON(http.StatusOK, application.ToApplicationResponse())
}

// UpdateStatus godoc
// @Summary Atualizar status da candidatura
// @Description Atualiza o status de uma candidatura
// @Tags Candidaturas
// @Accept json
// @Produce json
// @Param id path string true "ID da candidatura"
// @Param status body models.UpdateApplicationStatusRequest true "Novo status"
// @Success 200 {object} models.ApplicationResponse
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/applications/{id}/status [put]
func (h *ApplicationHandler) UpdateStatus(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	var req models.UpdateApplicationStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	application, err := h.service.UpdateStatus(id, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, application.ToApplicationResponse())
}

// Delete godoc
// @Summary Deletar candidatura
// @Description Remove uma candidatura existente
// @Tags Candidaturas
// @Accept json
// @Produce json
// @Param id path string true "ID da candidatura"
// @Success 204 "No Content"
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/applications/{id} [delete]
func (h *ApplicationHandler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	err = h.service.Delete(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusNoContent, nil)
}