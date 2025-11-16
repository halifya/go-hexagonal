package services

import (
	"bank/errs"
	"bank/logs"
	"bank/repository"
	"database/sql"

	"gorm.io/gorm"
)

type customerService struct {
	customerRepo repository.CustomerRepository
}

func NewCustomerService(customerRepo repository.CustomerRepository) customerService {
	return customerService{customerRepo: customerRepo}
}

func (c customerService) GetCustomers() ([]CustomerResponse, error) {
	customers, err := c.customerRepo.GetAll()
	if err != nil {
		logs.Error(err)
		return nil, errs.ErrInternalServerError()
	}

	customerResponse := []CustomerResponse{}
	for _, customer := range customers {
		customerResponse = append(customerResponse, CustomerResponse{
			Id:     customer.Id,
			Name:   customer.Name,
			Status: customer.Status,
		})
	}
	return customerResponse, nil
}

func (c customerService) GetCustomer(id int) (*CustomerResponse, error) {
	customer, err := c.customerRepo.GetById(id)
	if err != nil {

		if err == sql.ErrNoRows {
			logs.Error("Sql customer not found")
			return nil, errs.ErrNotFoundError("Customer not found")
		}

		if err == gorm.ErrRecordNotFound {
			logs.Error("Gorm customer not found")
			return nil, errs.ErrNotFoundError("Customer not found")
		}

		logs.Error(err)
		return nil, errs.ErrInternalServerError()
	}

	return &CustomerResponse{
		Id:     customer.Id,
		Name:   customer.Name,
		Status: customer.Status,
	}, nil
}
