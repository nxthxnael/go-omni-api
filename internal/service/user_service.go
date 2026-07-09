package service

import (
	"context"
	"errors"

	"github.com/nxthxnael/task-api-go/ent"
	"github.com/nxthxnael/task-api-go/ent/user"
	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	client *ent.Client
}

// CreateUserInput defines the expected JSON input for creating a user
type CreateUserInput struct {
	FirstName string
	LastName  string
	Email     string
	Password  string
}

// CreateUserInput defines the expected JSON input for login
type LoginUserInput struct {
	Email    string
	Password string
}

func NewUserService(client *ent.Client) *UserService {
	return &UserService{client: client}
}

// a custom error message for an already existing account
var ErrUserExists = errors.New("this account already exists")

// CreateUser handles the business logic for registering a user
func (s *UserService) CreateUser(ctx context.Context, input CreateUserInput) (*ent.User, error) {
	// check for email in the database
	exists, err := s.client.User.
		Query().
		Where(user.EmailEQ(input.Email)).
		Exist(ctx)

	// return the DB error if it goes south
	if err != nil {
		return nil, err
	}

	// returning the custom error if the user exists
	if exists {
		return nil, ErrUserExists
	}

	// secureing the password through hashing
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), 12) // using a cost 12, higher than the default(10)
	if err != nil {
		return nil, err
	}

	// saving the recieved user information to the database
	return s.client.User.Create().
		SetFirstName(input.FirstName).
		SetLastName(input.LastName).
		SetEmail(input.Email).
		SetPassword(string(hashedPassword)).
		Save(ctx)
}

// AuthenticateUser handles all business logic related to a user logging in
func (s *UserService) AuthenticateUser(ctx context.Context, input LoginUserInput) (*ent.User, error) {
	// look up user by email
	u, err := s.client.User.
		Query().
		Where(user.EmailEQ(input.Email)).
		Only(ctx)

	// handle the error if no user with email is found
	if err != nil {
		if ent.IsNotFound(err) {
			// we enter generic error messages so attackers don't know the specific cause
			return nil, errors.New("invalid email or password")
		}
		return nil, err
	}

	// verify the password using bcrypt
	err = bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(input.Password))
	if err != nil {
		return nil, errors.New("invalid email or password")
	}

	// return user if credentials match
	return u, nil
}
