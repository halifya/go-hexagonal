package handler

import (
	"bank/errs"
	"fmt"
	"net/http"
)

// Utility functions
func handleError(w http.ResponseWriter, err error) {
	switch appError := err.(type) {
	case errs.AppError:
		w.WriteHeader(appError.Code)
		fmt.Fprintln(w, appError.Message)
	case error:
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprintln(w, appError.Error())
	}
}
