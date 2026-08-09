package service

import (
	"github.com/naufalhakim23/go-service-template/internal/app/repository"
	"github.com/naufalhakim23/go-service-template/internal/pkg"
)

type ServiceOption struct {
	pkg.OptionsApplication
	Repository *repository.Repository
}

type Service struct {
	Item IItemService
}
