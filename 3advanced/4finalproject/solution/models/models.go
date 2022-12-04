package models

import (
	"github.com/google/uuid"
	"time"
)

type User struct {
	UserUuid uuid.UUID
	Username string
	Password string
}

type Question struct {
	QuestionUuid uuid.UUID
	UserUuid uuid.UUID
	Title string
	Description string
	CreatedAt time.Time
}

type Answer struct {
	AnswerUuid uuid.UUID
	UserUuid uuid.UUID
	Content string
	CreatedAt time.Time
}

type QuestionAnswers struct {
	QuestionUuid uuid.UUID
	AnswerUuid uuid.UUID
}

type Upvote struct {
	UserUuid uuid.UUID
	QuestionUuid uuid.UUID
	AnswerUuid uuid.UUID
}

type Session struct {
	UserUuid uuid.UUID
	Token uuid.UUID
}
