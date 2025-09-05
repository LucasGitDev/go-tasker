package api

import (
	"regexp"
	"strings"
)

// ValidationErrors representa erros de validação
type ValidationErrors struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// ValidateTaskRequest valida uma requisição de criação de tarefa
func ValidateTaskRequest(id string) []ValidationErrors {
	var errors []ValidationErrors

	// Valida ID
	if strings.TrimSpace(id) == "" {
		errors = append(errors, ValidationErrors{
			Field:   "id",
			Message: "ID da tarefa é obrigatório",
		})
	} else if len(id) > 100 {
		errors = append(errors, ValidationErrors{
			Field:   "id",
			Message: "ID da tarefa deve ter no máximo 100 caracteres",
		})
	}

	// Valida formato do ID (apenas letras, números, hífens e underscores)
	if id != "" {
		validIDPattern := regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)
		if !validIDPattern.MatchString(id) {
			errors = append(errors, ValidationErrors{
				Field:   "id",
				Message: "ID da tarefa deve conter apenas letras, números, hífens e underscores",
			})
		}
	}

	return errors
}

// ValidatePaginationParams valida parâmetros de paginação
func ValidatePaginationParams(page, limit int) []ValidationErrors {
	var errors []ValidationErrors

	if page < 1 {
		errors = append(errors, ValidationErrors{
			Field:   "page",
			Message: "Página deve ser maior que 0",
		})
	}

	if limit < 1 {
		errors = append(errors, ValidationErrors{
			Field:   "limit",
			Message: "Limite deve ser maior que 0",
		})
	} else if limit > 1000 {
		errors = append(errors, ValidationErrors{
			Field:   "limit",
			Message: "Limite deve ser no máximo 1000",
		})
	}

	return errors
}

// ValidateTaskID valida o formato de um ID de tarefa
func ValidateTaskID(id string) []ValidationErrors {
	var errors []ValidationErrors

	if strings.TrimSpace(id) == "" {
		errors = append(errors, ValidationErrors{
			Field:   "id",
			Message: "ID da tarefa é obrigatório",
		})
		return errors
	}

	// Valida formato do ID
	validIDPattern := regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)
	if !validIDPattern.MatchString(id) {
		errors = append(errors, ValidationErrors{
			Field:   "id",
			Message: "ID da tarefa deve conter apenas letras, números, hífens e underscores",
		})
	}

	return errors
}
