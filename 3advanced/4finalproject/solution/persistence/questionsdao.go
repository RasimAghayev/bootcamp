package persistence

import (
	"github.com/google/uuid"
	"golangdojo.com/golangdojo/bootcamp/3advanced/4finalproject/solution/models"
)

const (
	questionsTable = "questions"
	createQuestionsTable       = `
CREATE TABLE IF NOT EXISTS questions(
    question_uuid VARCHAR(36) NOT NULL PRIMARY KEY, 
    user_uuid VARCHAR(36) NOT NULL, title VARCHAR(255) NOT NULL, 
    description VARCHAR(255) NOT NULL, created_at TIMESTAMP NOT NULL);`
	selectQuestionsTable       = `SELECT question_uuid, user_uuid, title, description, created_at from questions`
)

var Questions QuestionDao

type QuestionDao interface {
	SelectQuestion(questionUuid uuid.UUID) (models.Question, bool)
	SelectQuestions(questionUuid uuid.UUID) []models.Question
	UpsertQuestion(question models.Question) error
	DeleteQuestion(questionUuid uuid.UUID) error
}
