package service

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"neetneko/backend/internal/model"
	"neetneko/backend/internal/repository"

	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	users *repository.UserRepository
}

var (
	ErrUsernameTaken      = errors.New("username already taken")
	ErrEmailTaken         = errors.New("email already taken")
	ErrUserNotExist       = errors.New("this email address is not registered")
	ErrInvalidCredentials = errors.New("invalid email or password")
)

// NewUserService returns a UserService that stores users in users.
func NewUserService(users *repository.UserRepository) *UserService {
	return &UserService{users: users}
}

// Register creates an account and returns the new user's ID. password is
// the raw password; it is hashed before it is stored.
// It returns ErrUsernameTaken or ErrEmailTaken if either is already in use.
// Two sign-ups at the same moment can both pass those checks; the loser then
// fails with sqlite3.ErrConstraintUnique from the insert.
func (s *UserService) Register(ctx context.Context, username string, password string, email string) (string, error) {
	_, err := s.users.GetByUsername(ctx, username)
	switch {
	case err == nil:
		return "", ErrUsernameTaken
	case !errors.Is(err, sql.ErrNoRows):
		return "", err
	}

	_, err = s.users.GetByEmail(ctx, email)
	switch {
	case err == nil:
		return "", ErrEmailTaken
	case !errors.Is(err, sql.ErrNoRows):
		return "", err
	}

	id, err := s.users.Insert(ctx, username, password, email)
	if err != nil {
		log.Print(err)
		return "", err
	}

	return id, nil
}

// Login checks an email and raw password and returns the user's ID.
// It returns ErrInvalidCredentials if the email is unknown or the password is
// wrong, without saying which, so it does not reveal who has an account.
func (s *UserService) Login(ctx context.Context, email string, password string) (string, error) {
	u, err := s.users.GetByEmail(ctx, email)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return "", ErrInvalidCredentials
	case err != nil:
		return "", err
	}

	err = s.users.ComparePassword(ctx, email, password)
	switch {
	case errors.Is(err, bcrypt.ErrMismatchedHashAndPassword):
		return "", ErrInvalidCredentials
	case err != nil:
		return "", err
	}

	return u.ID, nil
}

// Me returns the user with ID uuid, without the password hash.
// It returns ErrUserNotExist if there is no such user.
func (s *UserService) Me(ctx context.Context, uuid string) (*model.User, error) {
	u, err := s.users.GetByUUID(ctx, uuid)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return nil, ErrUserNotExist
	case err != nil:
		return nil, err
	}

	return u, nil
}

// SetAvatar saves path, the avatar's place in the bucket, for the user with ID uuid.
// It returns ErrUserNotExist if there is no such user.
func (s *UserService) SetAvatar(ctx context.Context, uuid string, path string) error {
	u, err := s.Me(ctx, uuid)
	if err != nil {
		return err
	}

	return s.users.Edit(ctx, u.Username, map[string]any{"AvatarURL": path})
}
