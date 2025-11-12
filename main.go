package main

import (
	"bank/handler"
	"bank/repository"
	"bank/services"
	"fmt"
	"net/http"

	_ "github.com/go-sql-driver/mysql"
	"github.com/gorilla/mux"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	// GORM connection for auto migrate
	gormDB, err := gorm.Open(mysql.Open("admin:admin_p@ssword@tcp(127.0.0.1:3307)/banking?parseTime=true"), &gorm.Config{})
	if err != nil {
		panic(err)
	}

	// Auto migrate
	err = gormDB.AutoMigrate(&repository.Customer{})
	if err != nil {
		panic(err)
	}

	fmt.Println("Database migration completed successfully!")

	customerRepository := repository.NewCustomerRepositoryDB(gormDB)
	customerService := services.NewCustomerService(customerRepository)
	customerHandler := handler.NewCustomerHandler(customerService)

	router := mux.NewRouter()
	router.HandleFunc("/customers", customerHandler.GetCustomers).Methods("GET")
	router.HandleFunc("/customers/{id}", customerHandler.GetCustomer).Methods("GET")

	http.ListenAndServe(":8080", router)
}
