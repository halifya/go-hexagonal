package services

import (
	"bank/repository"
	"database/sql"
	"errors"
	"log"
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
		log.Println(err)
		return nil, err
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
			return nil, errors.New("customer not found")
		}

		log.Println(err)
		return nil, err
	}
	return &CustomerResponse{
		Id:     customer.Id,
		Name:   customer.Name,
		Status: customer.Status,
	}, nil
}
