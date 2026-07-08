package service

import "github.com/nxthxnael/task-api-go/ent"

type UserSevice struct {
	client *ent.Client
}

func NewUserService(client *ent.Client) *UserSevice {
	return &UserSevice{client: client}
}
