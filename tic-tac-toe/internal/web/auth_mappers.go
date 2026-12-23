package web

import "tic-tac-toe/internal/domain"

// ToDomainSignUp преобразует web-DTO регистрации в доменную модель.
func ToDomainSignUp(dto SignUpRequestDTO) domain.SignUpRequest {
	return domain.SignUpRequest{
		Login:    dto.Login,
		Password: dto.Password,
	}
}
