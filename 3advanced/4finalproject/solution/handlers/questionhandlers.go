package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"golangdojo.com/golangdojo/bootcamp/3advanced/4finalproject/solution/managers"
	"golangdojo.com/golangdojo/bootcamp/3advanced/4finalproject/solution/models"
	"io"
	"log"
	"net/http"
	"strings"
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
		writeBadRequest(w)
		return
	}
	questions := managers.GetQuestions()

	w.Header().Add("Content-Type", "application/json")
	questionsJson, err := json.Marshal(questions)
	responseBody := getQuestionsResponse
	responseBody = strings.ReplaceAll(responseBody, "{questions}", string(questionsJson))
	fmt.Fprint(w, responseBody)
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
		writeBadRequest(w)
	}
}

func handleCreateQuestion(w http.ResponseWriter, r *http.Request) {
	question, err := getQuestion(r)
	if err != nil {
		log.Println("Unable to get question", err)
		writeBadRequest(w)
		return
	}
	err = managers.CreateQuestion(question)
	if err != nil {
		log.Println("Unable to create question", err)
		writeFailedRequest(w)
		return
	}
	writeCreatedRequest(w)
}

func handleDeleteQuestion(w http.ResponseWriter, r *http.Request) {
	user, err := getQuestion(r)
	if err != nil {
		log.Println("Unable to get question", err)
		writeBadRequest(w)
		return
	}
	err = managers.DeleteQuestion(user)
	if err != nil {
		log.Println("Unable to delete user", err)
		writeFailedRequest(w)
		return
	}
	writeSuccessfulRequest(w)
}

func getQuestion(r *http.Request) (models.Question, error) {
	var question models.Question
	body, err := io.ReadAll(r.Body)
	if err != nil {
		log.Println("Unable to read body")
		return models.Question{}, err
	}
	err = json.Unmarshal(body, &question)
	if err != nil {
		log.Println("Unable to unmarshal user")
		return models.Question{}, err
	}
	return question, nil
}