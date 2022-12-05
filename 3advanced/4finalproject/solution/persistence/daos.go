package persistence

import (
	"github.com/google/uuid"
	"golangdojo.com/golangdojo/bootcamp/3advanced/4finalproject/solution/models"
	"log"
)

const (
	answersTable = "answers"
	questionAnswersTable = "question_answers"
	upvotesTable = "upvotes"
	sessionsTable = "sessions"

	createAnswersTable         = `
CREATE TABLE IF NOT EXISTS answers(
    answer_uuid VARCHAR(36) NOT NULL PRIMARY KEY, 
    user_uuid VARCHAR(36) NOT NULL, 
    content VARCHAR(255) NOT NULL, 
    created_at TIMESTAMP NOT NULL);`
	createQuestionAnswersTable = `
CREATE TABLE IF NOT EXISTS question_answers(
    question_uuid VARCHAR(36) NOT NULL, 
    answer_uuid VARCHAR(36) NOT NULL);`
	createUpvotesTable         = `
CREATE TABLE IF NOT EXISTS upvotes(
    upvote_uuid VARCHAR(36) NOT NULL PRIMARY KEY, 
    question_uuid VARCHAR(36) NOT NULL, 
    answer_uuid VARCHAR(36) NOT NULL);`

	selectAnswersTable         = `SELECT answer_uuid, user_uuid, content, created_at from answers`
	selectQuestionAnswersTable = `SELECT question_uuid, answer_uuid from question_answers`
	selectUpvotesTable         = `SELECT user_uuid, question_uuid, answer_uuid from upvotes`
)
var Answers AnswerDao
var Upvotes UpvoteDao


type AnswerDao interface {
	SelectAnswer(answerUuid uuid.UUID) models.Answer
	UpsertAnswer(questionAnswers models.QuestionAnswers, answer models.Answer) bool
	DeleteAnswer(answerUuid uuid.UUID) bool
	SelectAnswers(questionUuid uuid.UUID) []models.Answer
}

type UpvoteDao interface {
	SelectUpvote(questionUuid uuid.UUID) []models.Upvote
}

func init() {
	Users = UserDaoImpl{}
	Questions = QuestionDaoImpl{}
	Sessions = SessionDaoImpl{}
	err := connectDatabase()
	if err != nil {
		log.Println("Unable to connect database", err)
		return
	}

	dropTable(usersTable)
	dropTable(questionsTable)
	dropTable(answersTable)
	dropTable(questionAnswersTable)
	dropTable(upvotesTable)
	dropTable(sessionsTable)

	creatTable(usersTable, createUsersTable)
	creatTable(questionsTable, createQuestionsTable)
	creatTable(answersTable, createAnswersTable)
	creatTable(questionAnswersTable, createQuestionAnswersTable)
	creatTable(upvotesTable, createUpvotesTable)
	creatTable(sessionsTable, createSessionsTable)
}
