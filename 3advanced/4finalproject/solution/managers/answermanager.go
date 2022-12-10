package managers

import (
	"errors"
	"github.com/google/uuid"
	"golangdojo.com/golangdojo/bootcamp/3advanced/4finalproject/solution/models"
	"golangdojo.com/golangdojo/bootcamp/3advanced/4finalproject/solution/persistence"
	"log"
	"time"
)

func CreateAnswer(request models.CreateAnswerRequest) (models.CreateAnswerResponse, error) {
	answer := models.Answer{
		AnswerUuid: uuid.New(),
		Content: request.Content,
		CreatedAt: time.Now().UnixMilli(),
	}
	questionAnswers := models.QuestionAnswers{
		QuestionUuid: request.QuestionUuid,
		AnswerUuid: answer.AnswerUuid,
	}

	if _, exists := persistence.Questions.SelectQuestion(request.QuestionUuid); !exists {
		log.Println("Unable to select question")
		return models.CreateAnswerResponse{}, errors.New("unable to select question")
	}

	if err := persistence.Answers.UpsertAnswer(answer); err != nil {
		log.Println("Unable to upsert answer", err)
		return models.CreateAnswerResponse{}, err
	}

	if err := persistence.QuestionAnswersS.InsertQuestionAnswers(questionAnswers); err != nil {
		log.Println("Unable to upsert questionAnswers", err)
		err := persistence.Answers.DeleteAnswer(answer.AnswerUuid)
		if err != nil {
			log.Println("Unable to delete upserted answer", err)
		}
		return models.CreateAnswerResponse{}, err
	}

	return models.CreateAnswerResponse{Answer: answer}, nil
}

func DeleteAnswer(request models.DeleteAnswerRequest) (models.DeleteAnswerResponse, error)  {
	if err := persistence.QuestionAnswersS.DeleteQuestionAnswersByAnswerUuid(request.AnswerUuid); err != nil {
		return models.DeleteAnswerResponse{}, errors.New("unable to delete questionAnswers")
	}

	if err := persistence.Answers.DeleteAnswer(request.AnswerUuid); err != nil {
		return models.DeleteAnswerResponse{}, errors.New("unable to delete answer")
	}

	return models.DeleteAnswerResponse{}, nil
}

func GetAnswers(request models.GetAnswersRequest) (models.GetAnswersResponse, error) {
	questionAnswersS := persistence.QuestionAnswersS.SelectQuestionAnswersByQuestionUuid(request.QuestionUuid)

	var answerUuids []uuid.UUID
	for _, questionAnswers := range questionAnswersS {
		answerUuids = append(answerUuids, questionAnswers.AnswerUuid)
	}
	answers := persistence.Answers.SelectAnswers(answerUuids)

	response := models.GetAnswersResponse{
		Answers: answers,
	}
	return response, nil
}