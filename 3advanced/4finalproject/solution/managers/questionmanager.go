package managers

import (
	"errors"
	"github.com/google/uuid"
	"golangdojo.com/golangdojo/bootcamp/3advanced/4finalproject/solution/models"
	"golangdojo.com/golangdojo/bootcamp/3advanced/4finalproject/solution/persistence"
	"time"
)

func CreateQuestion(question models.Question) error {
	_, exists := persistence.Sessions.SelectSession(question.UserUuid)
	if !exists {
		return errors.New("unable to select session")
	}
	question.QuestionUuid = uuid.New()
	question.CreatedAt = time.Now().UnixMilli()
	return persistence.Questions.UpsertQuestion(question)
}

func DeleteQuestion(question models.Question) error {
	_, exists := persistence.Sessions.SelectSession(question.UserUuid)
	if !exists {
		return errors.New("unable to select session")
	}
	return persistence.Questions.DeleteQuestion(question.QuestionUuid)
}

func GetQuestions() []models.Question {
	return persistence.Questions.SelectQuestions()
}