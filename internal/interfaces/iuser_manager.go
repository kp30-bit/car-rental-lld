package interfaces

import "rental-system/internal/domain"

type IUserManager interface {
	AddUser(user *domain.Users)
	GetUserById(id int) *domain.Users
}
