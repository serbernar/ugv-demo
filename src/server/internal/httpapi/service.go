package httpapi

import "ugv-pet/server-go/internal/domain"

type Service struct {
	st  domain.Store
	dom *domain.Service
}

func NewService(st domain.Store) *Service {
	return &Service{
		st:  st,
		dom: domain.NewService(st),
	}
}
