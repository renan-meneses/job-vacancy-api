package utils

import (
	"crypto/rand"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
)

// GenerateUUID - Gera um UUID v4
func GenerateUUID() string {
	return uuid.New().String()
}

// GenerateToken - Gera um token aleatório
func GenerateToken(length int) string {
	bytes := make([]byte, length)
	rand.Read(bytes)
	return fmt.Sprintf("%x", bytes)
}

// ValidateEmail - Valida formato de email
func ValidateEmail(email string) bool {
	re := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	return re.MatchString(email)
}

// ValidateCPF - Valida CPF brasileiro
func ValidateCPF(cpf string) bool {
	// Remover formatação
	cpf = strings.ReplaceAll(cpf, ".", "")
	cpf = strings.ReplaceAll(cpf, "-", "")

	// Deve ter 11 dígitos
	if len(cpf) != 11 {
		return false
	}

	// Não pode ter todos os números iguais
	if strings.Repeat(string(cpf[0]), 11) == cpf {
		return false
	}

	// Validar primeiro dígito
	sum := 0
	for i := 0; i < 9; i++ {
		sum += int(cpf[i]-'0') * (10 - i)
	}
	remainder := sum % 11
	if remainder < 2 {
		if cpf[9] != '0' {
			return false
		}
	} else {
		if cpf[9] != rune('1'-remainder+'0') {
			return false
		}
	}

	// Validar segundo dígito
	sum = 0
	for i := 0; i < 10; i++ {
		sum += int(cpf[i]-'0') * (11 - i)
	}
	remainder = sum % 11
	if remainder < 2 {
		if cpf[10] != '0' {
			return false
		}
	} else {
		if cpf[10] != rune('1'-remainder+'0') {
			return false
		}
	}

	return true
}

// FormatCPF - Formata CPF
func FormatCPF(cpf string) string {
	cpf = strings.ReplaceAll(cpf, ".", "")
	cpf = strings.ReplaceAll(cpf, "-", "")

	if len(cpf) != 11 {
		return cpf
	}

	return cpf[:3] + "." + cpf[3:6] + "." + cpf[6:9] + "-" + cpf[9:]
}

// FormatPhone - Formata telefone brasileiro
func FormatPhone(phone string) string {
	phone = strings.ReplaceAll(phone, "(", "")
	phone = strings.ReplaceAll(phone, ")", "")
	phone = strings.ReplaceAll(phone, "-", "")
	phone = strings.ReplaceAll(phone, " ", "")

	if len(phone) == 11 {
		return "(" + phone[:2] + ") " + phone[2:7] + "-" + phone[7:]
	}
	if len(phone) == 10 {
		return "(" + phone[:2] + ") " + phone[2:6] + "-" + phone[6:]
	}

	return phone
}

// TruncateString - Trunca uma string
func TruncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}

// Slugify - Converte string para slug
func Slugify(s string) string {
	s = strings.ToLower(s)
	s = strings.ReplaceAll(s, " ", "-")
	s = regexp.MustCompile(`[^a-z0-9-]`).ReplaceAllString(s, "")
	s = regexp.MustCompile(`-+`).ReplaceAllString(s, "-")
	return strings.Trim(s, "-")
}

// Contains - Verifica se array contém elemento
func Contains(arr []string, str string) bool {
	for _, s := range arr {
		if s == str {
			return true
		}
	}
	return false
}

// Unique - Remove duplicatas de array
func Unique(arr []string) []string {
	seen := make(map[string]bool)
	result := []string{}
	for _, s := range arr {
		if !seen[s] {
			seen[s] = true
			result = append(result, s)
		}
	}
	return result
}

// TimeAgo - Retorna tempo em formato relativo
func TimeAgo(t time.Time) string {
	now := time.Now()
	diff := now.Sub(t)

	if diff < time.Minute {
		return "agora mesmo"
	}
	if diff < time.Hour {
		minutes := int(diff.Minutes())
		if minutes == 1 {
			return "1 minuto atrás"
		}
		return fmt.Sprintf("%d minutos atrás", minutes)
	}
	if diff < time.Hour*24 {
		hours := int(diff.Hours())
		if hours == 1 {
			return "1 hora atrás"
		}
		return fmt.Sprintf("%d horas atrás", hours)
	}
	if diff < time.Hour*24*30 {
		days := int(diff.Hours() / 24)
		if days == 1 {
			return "1 dia atrás"
		}
		return fmt.Sprintf("%d dias atrás", days)
	}
	if diff < time.Hour*24*365 {
		months := int(diff.Hours() / 24 / 30)
		if months == 1 {
			return "1 mês atrás"
		}
		return fmt.Sprintf("%d meses atrás", months)
	}
	years := int(diff.Hours() / 24 / 365)
	if years == 1 {
		return "1 ano atrás"
	}
	return fmt.Sprintf("%d anos atrás", years)
}

// FormatSalary - Formata salário
func FormatSalary(salary float64) string {
	return "R$ " + FormatMoney(salary)
}

// FormatMoney - Formata valor monetário
func FormatMoney(amount float64) string {
	return strings.Replace(fmt.Sprintf("%.2f", amount), ".", ",", 1)
}

// FormatFileSize - Formata tamanho de arquivo
func FormatFileSize(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}