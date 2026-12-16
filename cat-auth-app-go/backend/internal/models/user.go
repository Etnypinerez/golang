// Package models define las estructuras de datos y validaciones de entrada/salida.
package models

import (
	"net/mail"
	"regexp"
	"strings"
	"time"
	"unicode"
)

// Letras (incluye acentos y ñ), separadas por un espacio, guion o apóstrofe.
var namePattern = regexp.MustCompile(`^[A-Za-zÀ-ÖØ-öø-ÿ]+(?:[ '\-][A-Za-zÀ-ÖØ-öø-ÿ]+)*$`)

type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type User struct {
	ID             int64
	FirstName      string
	LastName       string
	Email          string
	HashedPassword string
	IsActive       bool
	CreatedAt      time.Time
}

type UserOut struct {
	ID        int64     `json:"id"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

func (u User) ToOut() UserOut {
	return UserOut{
		ID:        u.ID,
		FirstName: u.FirstName,
		LastName:  u.LastName,
		Email:     u.Email,
		CreatedAt: u.CreatedAt,
	}
}

type RegisterRequest struct {
	FirstName       string `json:"first_name"`
	LastName        string `json:"last_name"`
	Email           string `json:"email"`
	Password        string `json:"password"`
	ConfirmPassword string `json:"confirm_password"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type TokenResponse struct {
	AccessToken string  `json:"access_token"`
	TokenType   string  `json:"token_type"`
	ExpiresIn   int     `json:"expires_in"`
	User        UserOut `json:"user"`
}

type EmailAvailability struct {
	Email     string `json:"email"`
	Available bool   `json:"available"`
}

func CollapseSpaces(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func NormalizeEmail(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

func IsValidEmail(s string) bool {
	s = strings.TrimSpace(s)
	if s == "" || strings.ContainsAny(s, " \t\r\n") {
		return false
	}
	addr, err := mail.ParseAddress(s)
	if err != nil || addr.Address != s {
		return false
	}
	parts := strings.Split(s, "@")
	if len(parts) != 2 || parts[0] == "" || !strings.Contains(parts[1], ".") {
		return false
	}
	domainParts := strings.Split(parts[1], ".")
	tld := domainParts[len(domainParts)-1]
	return len(tld) >= 2
}

func validateName(value, field, label string) (string, *FieldError) {
	cleaned := CollapseSpaces(value)
	if cleaned == "" {
		return "", &FieldError{Field: field, Message: "Este campo es obligatorio"}
	}
	runes := len([]rune(cleaned))
	if runes < 2 {
		return cleaned, &FieldError{Field: field, Message: "Debe tener al menos 2 caracteres"}
	}
	if runes > 50 {
		return cleaned, &FieldError{Field: field, Message: "Debe tener como máximo 50 caracteres"}
	}
	if !namePattern.MatchString(cleaned) {
		return cleaned, &FieldError{
			Field:   field,
			Message: "El " + label + " solo puede contener letras, espacios, guiones o apóstrofes",
		}
	}
	return cleaned, nil
}

// Validate normaliza los campos de registro y devuelve los errores encontrados.
func (r *RegisterRequest) Validate() []FieldError {
	var errs []FieldError

	if clean, fe := validateName(r.FirstName, "first_name", "nombre"); fe != nil {
		errs = append(errs, *fe)
	} else {
		r.FirstName = clean
	}

	if clean, fe := validateName(r.LastName, "last_name", "apellido"); fe != nil {
		errs = append(errs, *fe)
	} else {
		r.LastName = clean
	}

	r.Email = NormalizeEmail(r.Email)
	if r.Email == "" {
		errs = append(errs, FieldError{Field: "email", Message: "Este campo es obligatorio"})
	} else if !IsValidEmail(r.Email) {
		errs = append(errs, FieldError{Field: "email", Message: "Correo electrónico inválido"})
	}

	pwValid := true
	if r.Password == "" {
		pwValid = false
		errs = append(errs, FieldError{Field: "password", Message: "Este campo es obligatorio"})
	} else if len([]rune(r.Password)) < 8 {
		pwValid = false
		errs = append(errs, FieldError{Field: "password", Message: "Debe tener al menos 8 caracteres"})
	} else if len([]byte(r.Password)) > 72 {
		pwValid = false
		errs = append(errs, FieldError{Field: "password", Message: "La contraseña es demasiado larga"})
	} else {
		var hasUpper, hasLower, hasDigit, hasSpace bool
		for _, ch := range r.Password {
			switch {
			case unicode.IsUpper(ch):
				hasUpper = true
			case unicode.IsLower(ch):
				hasLower = true
			case unicode.IsDigit(ch):
				hasDigit = true
			case unicode.IsSpace(ch):
				hasSpace = true
			}
		}
		var missing []string
		if !hasUpper {
			missing = append(missing, "una mayúscula")
		}
		if !hasLower {
			missing = append(missing, "una minúscula")
		}
		if !hasDigit {
			missing = append(missing, "un número")
		}
		if len(missing) > 0 {
			pwValid = false
			errs = append(errs, FieldError{
				Field:   "password",
				Message: "La contraseña debe contener al menos " + strings.Join(missing, ", "),
			})
		} else if hasSpace {
			pwValid = false
			errs = append(errs, FieldError{Field: "password", Message: "La contraseña no puede contener espacios"})
		}
	}

	if r.ConfirmPassword == "" {
		errs = append(errs, FieldError{Field: "confirm_password", Message: "Este campo es obligatorio"})
	} else if pwValid && r.ConfirmPassword != r.Password {
		errs = append(errs, FieldError{Field: "confirm_password", Message: "Las contraseñas no coinciden"})
	}

	return errs
}

func (r *LoginRequest) Validate() []FieldError {
	var errs []FieldError
	r.Email = NormalizeEmail(r.Email)
	if r.Email == "" {
		errs = append(errs, FieldError{Field: "email", Message: "Este campo es obligatorio"})
	} else if !IsValidEmail(r.Email) {
		errs = append(errs, FieldError{Field: "email", Message: "Correo electrónico inválido"})
	}
	if r.Password == "" {
		errs = append(errs, FieldError{Field: "password", Message: "Este campo es obligatorio"})
	} else if len(r.Password) > 128 {
		errs = append(errs, FieldError{Field: "password", Message: "Debe tener como máximo 128 caracteres"})
	}
	return errs
}
