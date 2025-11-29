package repository

import "gorm.io/gorm"

type accountRepositoryDB struct {
	db *gorm.DB
}

func NewAccountRepositoryDB(db *gorm.DB) AccountRepository {
	return accountRepositoryDB{db: db}
}

func (r accountRepositoryDB) Create(account Account) (*Account, error) {
	err := r.db.Create(&account).Error
	if err != nil {
		return nil, err
	}
	return &account, nil
}

func (r accountRepositoryDB) GetAll(customerId int) ([]Account, error) {
	accounts := []Account{}
	err := r.db.Find(&accounts, "customer_id = ?", customerId).Error
	if err != nil {
		return nil, err
	}
	return accounts, nil
}
