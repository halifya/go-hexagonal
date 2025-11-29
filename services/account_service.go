package services

import (
	"bank/errs"
	"bank/logs"
	"bank/repository"
	"time"
)

type accountService struct {
	accRepo repository.AccountRepository
}

func NewAccountService(accRepo repository.AccountRepository) AccountService {
	return accountService{accRepo: accRepo}
}

func (s accountService) NewAccount(customerId int, request NewAccountRequest) (*AccountResponse, error) {
	// validate request
	if request.Amount < 5000 {
		return nil, errs.NewValidationError("Amount must be greater than 5000")
	}

	if request.AccountType != "saving" && request.AccountType != "checking" {
		return nil, errs.NewValidationError("Invalid account type")
	}

	account := repository.Account{
		CustomerId:  customerId,
		OpeningDate: time.Now().Format("2006-01-02 15:04:05"),
		AccountType: request.AccountType,
		Amount:      request.Amount,
		Status:      1,
	}

	newAccount, err := s.accRepo.Create(account)
	if err != nil {
		logs.Error(err)
		return nil, errs.ErrInternalServerError()
	}

	response := AccountResponse{
		AccountID:   newAccount.Id,
		OpeningDate: newAccount.OpeningDate,
		AccountType: newAccount.AccountType,
		Amount:      newAccount.Amount,
		Status:      newAccount.Status,
	}

	return &response, nil

}

func (s accountService) GetAccount(customerId int) ([]AccountResponse, error) {
	accounts, err := s.accRepo.GetAll(customerId)
	if err != nil {
		logs.Error(err)
		return nil, errs.ErrInternalServerError()
	}

	response := []AccountResponse{}
	for _, account := range accounts {
		response = append(response, AccountResponse{
			AccountID:   account.Id,
			OpeningDate: account.OpeningDate,
			AccountType: account.AccountType,
			Amount:      account.Amount,
			Status:      account.Status,
		})
	}
	return response, nil
}
