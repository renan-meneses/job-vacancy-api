package handlers

import (
	"net/http"
	"strconv"

	"job-vacancy-api/internal/models"
	"job-vacancy-api/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// PersonHandler - Handler de pessoas
type PersonHandler struct {
	service services.PersonService
}

// NewPersonHandler - Criar novo handler
func NewPersonHandler(service services.PersonService) *PersonHandler {
	return &PersonHandler{service: service}
}

// Create godoc
// @Summary Criar uma nova pessoa
// @Description Cria um novo cadastro de pessoa/candidato
// @Tags Pessoas
// @Accept json
// @Produce json
// @Param person body models.CreatePersonRequest true "Dados da pessoa"
// @Success 201 {object} models.PersonResponse
// @Failure 400 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/people [post]
func (h *PersonHandler) Create(c *gin.Context) {
	var req models.CreatePersonRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	person, err := h.service.Create(&req)
	if err != nil {
		if err.Error() == "email já cadastrado" || err.Error() == "cpf já cadastrado" {
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, person.ToPersonResponse())
}

// GetAll godoc
// @Summary Listar pessoas
// @Description Lista todas as pessoas com paginação
// @Tags Pessoas
// @Accept json
// @Produce json
// @Param page query int false "Número da página"
// @Param limit query int false "Limite de itens por página"
// @Param status query string false "Filtrar por status"
// @Success 200 {object} models.PaginatedResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/people [get]
func (h *PersonHandler) GetAll(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	status := c.Query("status")

	people, total, pagination, err := h.service.GetAll(page, limit, status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	responses := make([]models.PersonResponse, len(people))
	for i, p := range people {
		responses[i] = p.ToPersonResponse()
	}

	c.JSON(http.StatusOK, models.PaginatedResponse{
		Data:       responses,
		Pagination: pagination,
	})
}

// GetByID godoc
// @Summary Buscar pessoa por ID
// @Description Busca uma pessoa pelo seu ID
// @Tags Pessoas
// @Accept json
// @Produce json
// @Param id path string true "ID da pessoa"
// @Success 200 {object} models.PersonResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/people/{id} [get]
func (h *PersonHandler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	person, err := h.service.GetWithDetails(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Pessoa não encontrada"})
		return
	}

	c.JSON(http.StatusOK, person.ToPersonResponse())
}

// Search godoc
// @Summary Buscar pessoas
// @Description Busca pessoas por nome, email ou CPF
// @Tags Pessoas
// @Accept json
// @Produce json
// @Param q query string true "Termo de busca"
// @Param page query int false "Número da página"
// @Param limit query int false "Limite de itens por página"
// @Success 200 {object} models.PaginatedResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/people/search [get]
func (h *PersonHandler) Search(c *gin.Context) {
	query := c.Query("q")
	if query == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Parâmetro de busca é obrigatório"})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	people, total, pagination, err := h.service.Search(query, page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	responses := make([]models.PersonResponse, len(people))
	for i, p := range people {
		responses[i] = p.ToPersonResponse()
	}

	c.JSON(http.StatusOK, models.PaginatedResponse{
		Data:       responses,
		Pagination: pagination,
	})
}

// Update godoc
// @Summary Atualizar pessoa
// @Description Atualiza uma pessoa existente
// @Tags Pessoas
// @Accept json
// @Produce json
// @Param id path string true "ID da pessoa"
// @Param person body models.UpdatePersonRequest true "Dados atualizados"
// @Success 200 {object} models.PersonResponse
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/people/{id} [put]
func (h *PersonHandler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	var req models.UpdatePersonRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	person, err := h.service.Update(id, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, person.ToPersonResponse())
}

// Delete godoc
// @Summary Deletar pessoa
// @Description Remove uma pessoa existente
// @Tags Pessoas
// @Accept json
// @Produce json
// @Param id path string true "ID da pessoa"
// @Success 204 "No Content"
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/people/{id} [delete]
func (h *PersonHandler) Delete(c *gin.Context) {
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

// AddSkill godoc
// @Summary Adicionar habilidade
// @Description Adiciona uma habilidade a uma pessoa
// @Tags Pessoas
// @Accept json
// @Produce json
// @Param id path string true "ID da pessoa"
// @Param skill body models.AddSkillRequest true "Dados da habilidade"
// @Success 201 {object} models.PersonSkill
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/people/{id}/skills [post]
func (h *PersonHandler) AddSkill(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	var req models.AddSkillRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	skill, err := h.service.AddSkill(id, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, skill)
}

// RemoveSkill godoc
// @Summary Remover habilidade
// @Description Remove uma habilidade de uma pessoa
// @Tags Pessoas
// @Accept json
// @Produce json
// @Param id path string true "ID da pessoa"
// @Param skillId path string true "ID da habilidade"
// @Success 204 "No Content"
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/people/{id}/skills/{skillId} [delete]
func (h *PersonHandler) RemoveSkill(c *gin.Context) {
	personID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	skillID, err := uuid.Parse(c.Param("skillId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID da habilidade inválido"})
		return
	}

	err = h.service.RemoveSkill(personID, skillID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusNoContent, nil)
}

// AddExperience godoc
// @Summary Adicionar experiência
// @Description Adiciona uma experiência profissional a uma pessoa
// @Tags Pessoas
// @Accept json
// @Produce json
// @Param id path string true "ID da pessoa"
// @Param experience body models.AddExperienceRequest true "Dados da experiência"
// @Success 201 {object} models.ExperienceResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/people/{id}/experiences [post]
func (h *PersonHandler) AddExperience(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	var req models.AddExperienceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	experience, err := h.service.AddExperience(id, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, experience)
}

// UpdateExperience godoc
// @Summary Atualizar experiência
// @Description Atualiza uma experiência profissional
// @Tags Pessoas
// @Accept json
// @Produce json
// @Param id path string true "ID da pessoa"
// @Param expId path string true "ID da experiência"
// @Param experience body models.AddExperienceRequest true "Dados atualizados"
// @Success 200 {object} models.ExperienceResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/people/{id}/experiences/{expId} [put]
func (h *PersonHandler) UpdateExperience(c *gin.Context) {
	expID, err := uuid.Parse(c.Param("expId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	var req models.AddExperienceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	experience, err := h.service.UpdateExperience(expID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, experience)
}

// DeleteExperience godoc
// @Summary Remover experiência
// @Description Remove uma experiência profissional
// @Tags Pessoas
// @Accept json
// @Produce json
// @Param id path string true "ID da pessoa"
// @Param expId path string true "ID da experiência"
// @Success 204 "No Content"
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/people/{id}/experiences/{expId} [delete]
func (h *PersonHandler) DeleteExperience(c *gin.Context) {
	personID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	expID, err := uuid.Parse(c.Param("expId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID da experiência inválido"})
		return
	}

	err = h.service.DeleteExperience(personID, expID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusNoContent, nil)
}

// AddEducation godoc
// @Summary Adicionar educação
// @Description Adiciona uma formação educacional a uma pessoa
// @Tags Pessoas
// @Accept json
// @Produce json
// @Param id path string true "ID da pessoa"
// @Param education body models.AddEducationRequest true "Dados da educação"
// @Success 201 {object} models.EducationResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/people/{id}/educations [post]
func (h *PersonHandler) AddEducation(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	var req models.AddEducationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	education, err := h.service.AddEducation(id, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, education)
}

// DeleteEducation godoc
// @Summary Remover educação
// @Description Remove uma formação educacional
// @Tags Pessoas
// @Accept json
// @Produce json
// @Param id path string true "ID da pessoa"
// @Param eduId path string true "ID da educação"
// @Success 204 "No Content"
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/people/{id}/educations/{eduId} [delete]
func (h *PersonHandler) DeleteEducation(c *gin.Context) {
	personID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	eduID, err := uuid.Parse(c.Param("eduId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID da educação inválido"})
		return
	}

	err = h.service.DeleteEducation(personID, eduID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusNoContent, nil)
}