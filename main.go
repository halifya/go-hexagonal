package main

import (
	"bank/handler"
	"bank/logs"
	"bank/repository"
	"bank/services"
	"fmt"
	"log"
	"net/http"

	_ "github.com/go-sql-driver/mysql"
	"github.com/gorilla/mux"
	"github.com/spf13/viper"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func main() {
	initConfig()

	// Connect to database
	dns := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		viper.GetString("database.user"),
		viper.GetString("database.password"),
		viper.GetString("database.host"),
		viper.GetString("database.port"),
		viper.GetString("database.name"),
	)
	gormDB, err := gorm.Open(mysql.Open(dns), &gorm.Config{
		Logger: logger.Discard, // <-- ปิด log ทั้งหมด
	})
	if err != nil {
		panic(err)
	}

	// Auto migrate
	err = gormDB.AutoMigrate(&repository.Customer{}, &repository.Account{})
	if err != nil {
		panic(err)
	}

	fmt.Println("Database migration completed successfully!")

	customerRepository := repository.NewCustomerRepositoryDB(gormDB)
	customerRepositoryMock := repository.NewCustomerRepositoryMock()
	_ = customerRepository
	_ = customerRepositoryMock
	customerService := services.NewCustomerService(customerRepository)
	customerHandler := handler.NewCustomerHandler(customerService)

	accountRepository := repository.NewAccountRepositoryDB(gormDB)
	accountService := services.NewAccountService(accountRepository)
	accountHandler := handler.NewAccountHandler(accountService)

	router := mux.NewRouter()
	router.HandleFunc("/customers", customerHandler.GetCustomers).Methods("GET")
	router.HandleFunc("/customers/{id}", customerHandler.GetCustomer).Methods("GET")

	router.HandleFunc("/customers/{customerID}/accounts", accountHandler.GetAccounts).Methods("GET")
	router.HandleFunc("/customers/{customerID}/accounts", accountHandler.NewAccount).Methods("POST")

	port := viper.GetString("app.port")
	logs.Info("Server started at port : " + port)
	http.ListenAndServe(fmt.Sprintf(":%s", port), router)
}

func initConfig() {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	err := viper.ReadInConfig()
	if err != nil {
		log.Fatal(err)
	}
}
