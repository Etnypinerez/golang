// Package services contiene la lógica de negocio separada de las rutas HTTP.
package services

import (
	"database/sql"
	"errors"
	"strings"
	"time"

	"cat-explorer/internal/models"
	"cat-explorer/internal/security"
)

var (
	ErrEmailTaken     = errors.New("el correo electrónico ya está registrado")
	ErrBadCredentials = errors.New("correo o contraseña incorrectos")
	ErrUserInactive   = errors.New("usuario inactivo")
)

type UserService struct {
	db *sql.DB
}

func NewUserService(db *sql.DB) *UserService {
	return &UserService{db: db}
}

func (s *UserService) GetByEmail(email string) (*models.User, error) {
	email = models.NormalizeEmail(email)
	row := s.db.QueryRow(
		`SELECT id, first_name, last_name, email, hashed_password, is_active, created_at
		 FROM users WHERE email = ?`, email,
	)
	return scanUser(row)
}

func (s *UserService) GetByID(id int64) (*models.User, error) {
	row := s.db.QueryRow(
		`SELECT id, first_name, last_name, email, hashed_password, is_active, created_at
		 FROM users WHERE id = ?`, id,
	)
	return scanUser(row)
}

func (s *UserService) Create(req models.RegisterRequest) (*models.User, error) {
	existing, err := s.GetByEmail(req.Email)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, ErrEmailTaken
	}

	hashed, err := security.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	res, err := s.db.Exec(
		`INSERT INTO users (first_name, last_name, email, hashed_password, is_active, created_at)
		 VALUES (?, ?, ?, ?, 1, ?)`,
		req.FirstName, req.LastName, req.Email, hashed, now,
	)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return nil, ErrEmailTaken
		}
		return nil, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}

	return &models.User{
		ID:             id,
		FirstName:      req.FirstName,
		LastName:       req.LastName,
		Email:          req.Email,
		HashedPassword: hashed,
		IsActive:       true,
		CreatedAt:      now,
	}, nil
}

func (s *UserService) Authenticate(email, password string) (*models.User, error) {
	user, err := s.GetByEmail(email)
	if err != nil {
		return nil, err
	}
	if user == nil {
		// Igualar tiempos de respuesta cuando el correo no existe
		security.VerifyPassword(password, security.DummyHash)
		return nil, ErrBadCredentials
	}
	if !security.VerifyPassword(password, user.HashedPassword) {
		return nil, ErrBadCredentials
	}
	if !user.IsActive {
		return nil, ErrUserInactive
	}
	return user, nil
}

func scanUser(row *sql.Row) (*models.User, error) {
	var u models.User
	var active int
	err := row.Scan(&u.ID, &u.FirstName, &u.LastName, &u.Email, &u.HashedPassword, &active, &u.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	u.IsActive = active != 0
	return &u, nil
}
