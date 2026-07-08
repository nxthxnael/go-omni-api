package service

import (
	"context"

	"github.com/nxthxnael/task-api-go/ent"
	"golang.org/x/crypto/bcrypt"
)

type UserSevice struct {
	client *ent.Client
}

func NewUserService(client *ent.Client) *UserSevice {
	return &UserSevice{client: client}
}

// CreateUser handles the business logic for registering a user
func (s *UserSevice) CreateUser(ctx context.Context, firstName, lastName, email, password string) (*ent.User, error) {
	// secureing the password through hashing
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), 12) // using a cost 12, higher than the default(10)
	if err != nil {
		return nil, err
	}

	// saving the recieved user information to the database
	return s.client.User.Create().
		SetFirstName(firstName).
		SetLastName(lastName).
		SetEmail(email).
		SetPassword(string(hashedPassword)).
		Save(ctx)
}
