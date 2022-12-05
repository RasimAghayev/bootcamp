package managers

import (
	"errors"
	"github.com/google/uuid"
	"golangdojo.com/golangdojo/bootcamp/3advanced/4finalproject/solution/models"
	"golangdojo.com/golangdojo/bootcamp/3advanced/4finalproject/solution/persistence"
	"time"
)

func CreateQuestion(userUuid uuid.UUID, request models.CreateQuestionRequest) (models.CreateQuestionResponse, error) {
	question := models.Question{
		QuestionUuid: uuid.New(),
		UserUuid: userUuid,
		Title: request.Title,
		Description: request.Description,
		CreatedAt: time.Now().UnixMilli(),
	}
	return models.CreateQuestionResponse{}, persistence.Questions.UpsertQuestion(question)
}

func DeleteQuestion(userUuid uuid.UUID, request models.DeleteQuestionRequest) (models.CreateQuestionResponse, error)  {
	question, exists := persistence.Questions.SelectQuestion(request.QuestionUuid)
	if !exists {
		return models.CreateQuestionResponse{}, errors.New("unable to select question")
	}

	if question.UserUuid != userUuid {
		return models.CreateQuestionResponse{}, errors.New("unable to delete question by unauthorized user")
	}

	return models.CreateQuestionResponse{}, persistence.Questions.DeleteQuestion(request.QuestionUuid)
}

func GetQuestions() (models.GetQuestionsResponse, error) {
	questions := persistence.Questions.SelectQuestions()
	response := models.GetQuestionsResponse{
		Questions: questions,
	}
	return response, nil
}