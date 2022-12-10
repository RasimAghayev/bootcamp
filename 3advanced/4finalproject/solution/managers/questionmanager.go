package managers

import (
	"errors"
	"github.com/google/uuid"
	"golangdojo.com/golangdojo/bootcamp/3advanced/4finalproject/solution/models"
	"golangdojo.com/golangdojo/bootcamp/3advanced/4finalproject/solution/persistence"
	"time"
)

func CreateQuestion(request models.CreateQuestionRequest) (models.CreateQuestionResponse, error) {
	question := models.Question{
		QuestionUuid: uuid.New(),
		Title: request.Title,
		Description: request.Description,
		CreatedAt: time.Now().UnixMilli(),
	}
	return models.CreateQuestionResponse{Question: question}, persistence.Questions.UpsertQuestion(question)
}

func DeleteQuestion(request models.DeleteQuestionRequest) (models.DeleteQuestionResponse, error)  {
	questionAnswersS := persistence.QuestionAnswersS.SelectQuestionAnswersByQuestionUuid(request.QuestionUuid)

	var answerUuids []uuid.UUID
	for _, questionAnswers := range questionAnswersS {
		answerUuids = append(answerUuids, questionAnswers.AnswerUuid)
	}
	if err := persistence.Answers.DeleteAnswers(answerUuids); err != nil {
		return models.DeleteQuestionResponse{}, errors.New("unable to delete answers")
	}

	if err := persistence.Questions.DeleteQuestion(request.QuestionUuid); err != nil {
		return models.DeleteQuestionResponse{}, errors.New("unable to delete question")
	}

	if err := persistence.QuestionAnswersS.DeleteQuestionAnswersByQuestionUuid(request.QuestionUuid); err != nil {
		return models.DeleteQuestionResponse{}, errors.New("unable to delete questionAnswers")
	}

	return models.DeleteQuestionResponse{}, nil
}

func GetQuestions() (models.GetQuestionsResponse, error) {
	questions := persistence.Questions.SelectQuestions()
	response := models.GetQuestionsResponse{
		Questions: questions,
	}
	return response, nil
}