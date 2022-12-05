package models

import (
	"github.com/google/uuid"
	"time"
)

type User struct {
	UserUuid uuid.UUID `json:"user_uuid"`
	Username string `json:"username"`
	Password string `json:"password"`
}

type Question struct {
	QuestionUuid uuid.UUID `json:"question_uuid"`
	UserUuid uuid.UUID `json:"user_uuid"`
	Title string `json:"title"`
	Description string `json:"description"`
	CreatedAt int64 `json:"created_at"`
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
