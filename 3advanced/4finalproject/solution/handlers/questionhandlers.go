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

const (
	getQuestionsResponse = `
{
	"questions":{questions}
}
`
)

func handleQuestions(w http.ResponseWriter, r *http.Request) {
	err := validateGetQuestionsRequest(r)
	if err != nil {
		log.Println("Unable to validate request", err)
		writeResponse(w, http.StatusBadRequest, nil)
		return
	}
	response, err := managers.GetQuestions()
	if err != nil {
		log.Println("Unable to get questions", err)
		writeResponse(w, http.StatusServiceUnavailable, nil)
	}
	writeResponse(w, http.StatusOK, response)
}

func validateGetQuestionsRequest(r *http.Request) error {
	if r.Method != "GET" {
		return errors.New("get questions request method isn't POST")
	}
	return nil
}

func handleQuestion(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case "POST":
		handleCreateQuestion(w, r)
	case "DELETE":
		handleDeleteQuestion(w, r)
	default:
		log.Println("Unable to handle question request")
		writeResponse(w, http.StatusBadRequest, nil)
	}
}

func handleCreateQuestion(w http.ResponseWriter, r *http.Request) {
	sessionToken, exists := getSessionToken(r)
	if !exists {
		log.Println("Unable to get session token")
		writeResponse(w, http.StatusBadRequest, nil)
	}

	request, err := getCreateQuestionRequest(r)
	if err != nil {
		log.Println("Unable to get request", err)
		writeResponse(w, http.StatusBadRequest, nil)
		return
	}

	user, isAuthenticated := managers.IsAuthenticated(sessionToken)
	if !isAuthenticated {
		log.Println("Unable to authenticate user")
		writeResponse(w, http.StatusUnauthorized, nil)
	}

	response, err := managers.CreateQuestion(user.UserUuid, request)
	if err != nil {
		log.Println("Unable to create question", err)
		writeResponse(w, http.StatusServiceUnavailable, nil)
		return
	}
	writeResponse(w, http.StatusOK, response)
}

func handleDeleteQuestion(w http.ResponseWriter, r *http.Request) {
	sessionToken, exists := getSessionToken(r)
	if !exists {
		log.Println("Unable to get session token")
		writeResponse(w, http.StatusBadRequest, nil)
	}

	request, err := getDeleteQuestionRequest(r)
	if err != nil {
		log.Println("Unable to get question", err)
		writeResponse(w, http.StatusBadRequest, nil)
		return
	}

	user, isAuthenticated := managers.IsAuthenticated(sessionToken)
	if !isAuthenticated {
		log.Println("Unable to authenticate user")
		writeResponse(w, http.StatusUnauthorized, nil)
	}

	response, err := managers.DeleteQuestion(user.UserUuid, request)
	if err != nil {
		log.Println("Unable to delete question", err)
		writeResponse(w, http.StatusServiceUnavailable, nil)
		return
	}

	writeResponse(w, http.StatusOK, response)
}

func getCreateQuestionRequest(r *http.Request) (models.CreateQuestionRequest, error) {
	var request models.CreateQuestionRequest
	body, err := io.ReadAll(r.Body)
	if err != nil {
		log.Println("Unable to read body")
		return models.CreateQuestionRequest{}, err
	}
	err = json.Unmarshal(body, &request)
	if err != nil {
		log.Println("Unable to unmarshal user")
		return models.CreateQuestionRequest{}, err
	}
	return request, nil
}

func getDeleteQuestionRequest(r *http.Request) (models.DeleteQuestionRequest, error) {
	var request models.DeleteQuestionRequest
	body, err := io.ReadAll(r.Body)
	if err != nil {
		log.Println("Unable to read body")
		return models.DeleteQuestionRequest{}, err
	}
	err = json.Unmarshal(body, &request)
	if err != nil {
		log.Println("Unable to unmarshal user")
		return models.DeleteQuestionRequest{}, err
	}
	return request, nil
}