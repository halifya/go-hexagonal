package repository

type customerRepositoryMock struct {
	customer []Customer
}

func NewCustomerRepositoryMock() customerRepositoryMock {
	customers := []Customer{
		{
			Id:     1,
			Name:   "John Doe",
			Status: 1,
		},
		{
			Id:     2,
			Name:   "Jane Doe",
			Status: 1,
		},
	}
	return customerRepositoryMock{
		customer: customers,
	}
}

func (c customerRepositoryMock) GetAll() ([]Customer, error) {
	return c.customer, nil
}

func (c customerRepositoryMock) GetById(id int) (*Customer, error) {
	for _, customer := range c.customer {
		if customer.Id == id {
			return &customer, nil
		}
	}
	return nil, nil
}
