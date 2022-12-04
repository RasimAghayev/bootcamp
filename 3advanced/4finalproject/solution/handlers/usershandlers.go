package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"golangdojo.com/golangdojo/bootcamp/3advanced/4finalproject/solution/managers"
	"golangdojo.com/golangdojo/bootcamp/3advanced/4finalproject/solution/models"
	"log"
	"net/http"
)

func handleSignUp(w http.ResponseWriter, r *http.Request) {
	err := validateSignUpRequest(r)
	if err != nil {
		log.Println("Unable to validate request", err)
		writeBadRequest(w)
		return
	}
	user, err := getUser(r)
	if err != nil {
		log.Println("Unable to get user", err)
		writeBadRequest(w)
		return
	}
	user, err = managers.SignUp(user)
	if err != nil {
		log.Println("Unable to sign up user", err)
		writeFailedRequest(w)
		return
	}
	writeCreatedRequest(w)
}

func handleSignIn(w http.ResponseWriter, r *http.Request) {
	err := validateSignInRequest(r)
	if err != nil {
		log.Println("Unable to validate request", err)
		writeBadRequest(w)
		return
	}
	user, err := getUser(r)
	if err != nil {
		log.Println("Unable to get user", err)
		writeBadRequest(w)
		return
	}
	user, err = managers.SignIn(user)
	if err != nil {
		log.Println("Unable to sign in user", err)
		writeFailedRequest(w)
		return
	}
	writeSuccessfulRequest(w)
}

func handleSignOut(w http.ResponseWriter, r *http.Request) {
	err := validateSignOutRequest(r)
	if err != nil {
		log.Println("Unable to validate request", err)
		writeBadRequest(w)
		return
	}
	user, err := getUser(r)
	if err != nil {
		log.Println("Unable to get user", err)
		writeBadRequest(w)
		return
	}
	err = managers.SignOut(user)
	if err != nil {
		log.Println("Unable to sign out user", err)
		writeFailedRequest(w)
		return
	}
	writeSuccessfulRequest(w)
}

func validateSignUpRequest(r *http.Request) error {
	if r.Method != "POST" {
		return errors.New("sign up request method isn't GET")
	}
	if r.Header.Get("Accept") != "application/json" {
		return errors.New("sign up request Accept header isn't application/json")
	}
	return nil
}

func validateSignInRequest(r *http.Request) error {
	if r.Method != "POST" {
		return errors.New("sign in request method isn't POST")
	}
	if r.Header.Get("Accept") != "application/json" {
		return errors.New("sign in request Accept header isn't application/json")
	}
	return nil
}

func validateSignOutRequest(r *http.Request) error {
	if r.Method != "POST" {
		return errors.New("sign out request method isn't POST")
	}
	if r.Header.Get("Accept") != "application/json" {
		return errors.New("sign out request Accept header isn't application/json")
	}
	return nil
}

func writeBadRequest(w http.ResponseWriter) {
	w.WriteHeader(http.StatusBadRequest)
	fmt.Fprint(w, "Bad request")
}

func writeFailedRequest(w http.ResponseWriter) {
	w.WriteHeader(http.StatusServiceUnavailable)
	fmt.Fprint(w, "Failed request")
}

func writeCreatedRequest(w http.ResponseWriter) {
	w.WriteHeader(http.StatusCreated)
	fmt.Fprint(w, "Created request")
}

func writeSuccessfulRequest(w http.ResponseWriter) {
	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, "Successful request")
}

func getUser(r *http.Request) (models.User, error) {
	var user models.User
	var decoder = json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	err := decoder.Decode(&user)
	if err != nil {
		log.Println("Unable to decode user")
		return models.User{}, err
	}
	return user, nil
}