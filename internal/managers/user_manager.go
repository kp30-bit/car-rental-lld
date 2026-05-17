package managers

import (
	"rental-system/internal/domain"
	"rental-system/internal/interfaces"
)

var _ interfaces.IUserManager = (*UserManager)(nil) //compile time check if UserManager struct satisfies UserManager interface

type UserManager struct {
	UserMap map[int]*domain.Users
}

func NewUserManager() *UserManager {
	return &UserManager{
		UserMap: make(map[int]*domain.Users),
	}
}

func (um *UserManager) AddUser(user *domain.Users) {
	um.UserMap[user.UserId] = user
}

func (um *UserManager) GetUserById(id int) *domain.Users {
	if user, ok := um.UserMap[id]; ok {
		return user
	}
	return nil
}
