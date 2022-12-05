package handlers

import (
	"encoding/json"
	"errors"
	"golangdojo.com/golangdojo/bootcamp/3advanced/4finalproject/solution/managers"
	"golangdojo.com/golangdojo/bootcamp/3advanced/4finalproject/solution/models"
	"io"
	"log"
	"net/http"
)

func handleSignUp(w http.ResponseWriter, r *http.Request) {
	err := validateSignUpRequest(r)
	if err != nil {
		log.Println("Unable to validate request", err)
		writeResponse(w, http.StatusBadRequest, nil)
		return
	}
	request, err := getSignUpRequest(r)
	if err != nil {
		log.Println("Unable to get request", err)
		writeResponse(w, http.StatusBadRequest, nil)
		return
	}
	response, err := managers.SignUp(request)
	if err != nil {
		log.Println("Unable to sign up user", err)
		writeResponse(w, http.StatusServiceUnavailable, nil)
		return
	}

	writeResponse(w, http.StatusCreated, response)
}

func handleSignIn(w http.ResponseWriter, r *http.Request) {
	err := validateSignInRequest(r)
	if err != nil {
		log.Println("Unable to validate request", err)
		writeResponse(w, http.StatusBadRequest, nil)
		return
	}
	signInRequest, err := getSignInRequest(r)
	if err != nil {
		log.Println("Unable to get request", err)
		writeResponse(w, http.StatusBadRequest, nil)
		return
	}
	response, err := managers.SignIn(signInRequest)
	if err != nil {
		log.Println("Unable to sign in user", err)
		writeResponse(w, http.StatusServiceUnavailable, response)
		return
	}

	writeResponse(w, http.StatusOK, response)
}

func handleSignOut(w http.ResponseWriter, r *http.Request) {
	err := validateSignOutRequest(r)
	if err != nil {
		log.Println("Unable to validate request", err)
		writeResponse(w, http.StatusBadRequest, nil)
		return
	}
	request, err := getSignOutRequest(r)
	if err != nil {
		log.Println("Unable to get request", err)
		writeResponse(w, http.StatusBadRequest, nil)
	}
	err = managers.SignOut(request)
	if err != nil {
		log.Println("Unable to sign out user", err)
		writeResponse(w, http.StatusServiceUnavailable, nil)
		return
	}

	writeResponse(w, http.StatusOK, nil)
}

func validateSignUpRequest(r *http.Request) error {
	if r.Method != "POST" {
		return errors.New("sign up request method isn't GET")
	}
	return nil
}

func validateSignInRequest(r *http.Request) error {
	if r.Method != "POST" {
		return errors.New("sign in request method isn't POST")
	}
	return nil
}

func validateSignOutRequest(r *http.Request) error {
	if r.Method != "POST" {
		return errors.New("sign out request method isn't POST")
	}
	return nil
}

func getSignUpRequest(r *http.Request) (models.SignUpRequest, error) {
	var signUpRequest models.SignUpRequest
	body, err := io.ReadAll(r.Body)
	if err != nil {
		log.Println("Unable to read body")
		return models.SignUpRequest{}, err
	}
	err = json.Unmarshal(body, &signUpRequest)
	if err != nil {
		log.Println("Unable to unmarshal user")
		return models.SignUpRequest{}, err
	}
	return signUpRequest, nil
}

func getSignInRequest(r *http.Request) (models.SignInRequest, error) {
	var signInRequest models.SignInRequest
	body, err := io.ReadAll(r.Body)
	if err != nil {
		log.Println("Unable to read body")
		return models.SignInRequest{}, err
	}
	err = json.Unmarshal(body, &signInRequest)
	if err != nil {
		log.Println("Unable to unmarshal user")
		return models.SignInRequest{}, err
	}
	return signInRequest, nil
}

func getSignOutRequest(r *http.Request) (models.SignOutRequest, error) {
	var signOutRequest models.SignOutRequest
	body, err := io.ReadAll(r.Body)
	if err != nil {
		log.Println("Unable to read body")
		return models.SignOutRequest{}, err
	}
	err = json.Unmarshal(body, &signOutRequest)
	if err != nil {
		log.Println("Unable to unmarshal user")
		return models.SignOutRequest{}, err
	}
	return signOutRequest, nil
}
