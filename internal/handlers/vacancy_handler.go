package handlers

import (
	"net/http"
	"strconv"

	"job-vacancy-api/internal/models"
	"job-vacancy-api/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// VacancyHandler - Handler de vagas
type VacancyHandler struct {
	service services.VacancyService
}

// NewVacancyHandler - Criar novo handler
func NewVacancyHandler(service services.VacancyService) *VacancyHandler {
	return &VacancyHandler{service: service}
}

// Create godoc
// @Summary Criar uma nova vaga
// @Description Cria uma nova vaga de emprego
// @Tags Vagas
// @Accept json
// @Produce json
// @Param vacancy body models.CreateVacancyRequest true "Dados da vaga"
// @Success 201 {object} models.VacancyResponse
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/vacancies [post]
func (h *VacancyHandler) Create(c *gin.Context) {
	var req models.CreateVacancyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	vacancy, err := h.service.Create(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, vacancy.ToVacancyResponse())
}

// GetAll godoc
// @Summary Listar vagas
// @Description Lista todas as vagas com paginação
// @Tags Vagas
// @Accept json
// @Produce json
// @Param page query int false "Número da página"
// @Param limit query int false "Limite de itens por página"
// @Param status query string false "Filtrar por status (open, closed, filled)"
// @Success 200 {object} models.PaginatedResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/vacancies [get]
func (h *VacancyHandler) GetAll(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	status := c.Query("status")

	vacancies, total, pagination, err := h.service.GetAll(page, limit, status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Converter para responses
	responses := make([]models.VacancyResponse, len(vacancies))
	for i, v := range vacancies {
		responses[i] = v.ToVacancyResponse()
	}

	c.JSON(http.StatusOK, models.PaginatedResponse{
		Data:       responses,
		Pagination: pagination,
	})
}

// GetByID godoc
// @Summary Buscar vaga por ID
// @Description Busca uma vaga pelo seu ID
// @Tags Vagas
// @Accept json
// @Produce json
// @Param id path string true "ID da vaga"
// @Success 200 {object} models.VacancyResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/vacancies/{id} [get]
func (h *VacancyHandler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	vacancy, err := h.service.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Vaga não encontrada"})
		return
	}

	c.JSON(http.StatusOK, vacancy.ToVacancyResponse())
}

// Search godoc
// @Summary Buscar vagas
// @Description Busca vagas por título, descrição, empresa ou localização
// @Tags Vagas
// @Accept json
// @Produce json
// @Param q query string true "Termo de busca"
// @Param page query int false "Número da página"
// @Param limit query int false "Limite de itens por página"
// @Success 200 {object} models.PaginatedResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/vacancies/search [get]
func (h *VacancyHandler) Search(c *gin.Context) {
	query := c.Query("q")
	if query == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Parâmetro de busca é obrigatório"})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	vacancies, total, pagination, err := h.service.Search(query, page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	responses := make([]models.VacancyResponse, len(vacancies))
	for i, v := range vacancies {
		responses[i] = v.ToVacancyResponse()
	}

	c.JSON(http.StatusOK, models.PaginatedResponse{
		Data:       responses,
		Pagination: pagination,
	})
}

// Update godoc
// @Summary Atualizar vaga
// @Description Atualiza uma vaga existente
// @Tags Vagas
// @Accept json
// @Produce json
// @Param id path string true "ID da vaga"
// @Param vacancy body models.UpdateVacancyRequest true "Dados atualizados"
// @Success 200 {object} models.VacancyResponse
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/vacancies/{id} [put]
func (h *VacancyHandler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	var req models.UpdateVacancyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	vacancy, err := h.service.Update(id, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, vacancy.ToVacancyResponse())
}

// Delete godoc
// @Summary Deletar vaga
// @Description Remove uma vaga existente
// @Tags Vagas
// @Accept json
// @Produce json
// @Param id path string true "ID da vaga"
// @Success 204 "No Content"
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/vacancies/{id} [delete]
func (h *VacancyHandler) Delete(c *gin.Context) {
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

// GetStatistics godoc
// @Summary Estatísticas de vagas
// @Description Retorna estatísticas das vagas
// @Tags Vagas
// @Accept json
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/vacancies/statistics [get]
func (h *VacancyHandler) GetStatistics(c *gin.Context) {
	stats, err := h.service.GetStatistics()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, stats)
}

// ErrorResponse - Estrutura de resposta de erro
type ErrorResponse struct {
	Error string `json:"error"`
}