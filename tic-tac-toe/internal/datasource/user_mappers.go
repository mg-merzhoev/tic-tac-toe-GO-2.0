package datasource

import "tic-tac-toe/internal/domain"

func UserToDatasource(u domain.User) User {
	return User{
		ID:           u.ID,
		Login:        u.Login,
		PasswordHash: u.PasswordHash,
	}
}

func UserToDomain(u User) domain.User {
	return domain.User{
		ID:           u.ID,
		Login:        u.Login,
		PasswordHash: u.PasswordHash,
	}
}
