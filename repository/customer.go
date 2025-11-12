package repository

type Customer struct {
	Id     int    `gorm:"primaryKey;column:id" db:"id"`
	Name   string `gorm:"column:name" db:"name"`
	Status int    `gorm:"column:status" db:"status"`
}

func (Customer) TableName() string {
	return "customer"
}

type CustomerRepository interface {
	GetAll() ([]Customer, error)
	GetById(int) (*Customer, error)
}
