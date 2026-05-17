package interfaces

import "rental-system/internal/domain"

type IUserManager interface {
	GetUserById(id int) *domain.Users
}
