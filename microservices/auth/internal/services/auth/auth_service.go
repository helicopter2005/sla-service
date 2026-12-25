package auth

import (
	"context"
	"fmt"
	"golang.org/x/crypto/bcrypt"
	"sla/microservices/auth/internal/models"
)

type Store interface {
	Active(context.Context, string) (models.User, error)
	Save(string, string, string) error
}
type Service struct{ Users Store }

func (s Service) Login(ctx context.Context, login, pwd string) (models.Identity, bool) {
	u, err := s.Users.Active(ctx, login)
	return u.Identity, err == nil && bcrypt.CompareHashAndPassword([]byte(u.Hash), []byte(pwd)) == nil
}
func (s Service) Seed(password string) error {
	for i, role := range []string{"admin", "dispatcher", "engineer"} {
		hash, err := bcrypt.GenerateFromPassword([]byte(password), 12)
		if err != nil {
			return err
		}
		if err = s.Users.Save(fmt.Sprintf("00000000-0000-4000-8000-%012d", i+1), role, string(hash)); err != nil {
			return err
		}
	}
	return nil
}
