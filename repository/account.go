package repository

type Account struct {
	Id          int     `gorm:"primaryKey;column:id" db:"id"`
	CustomerId  int     `gorm:"column:customer_id" db:"customer_id"`
	OpeningDate string  `gorm:"column:opening_date" db:"opening_date"`
	AccountType string  `gorm:"column:account_type" db:"account_type"`
	Amount      float64 `gorm:"column:amount" db:"amount"`
	Status      int     `gorm:"column:status" db:"status"`
}

// Port
type AccountRepository interface {
	Create(Account) (*Account, error)
	GetAll(int) ([]Account, error)
}
