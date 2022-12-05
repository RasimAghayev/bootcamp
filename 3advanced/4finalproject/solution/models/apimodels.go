package models

import "github.com/google/uuid"

type SignUpRequest struct {
	Username string
	Password string
}

type SignUpResponse struct {
	UserUuid uuid.UUID
	SessionToken uuid.UUID
}

type SignInRequest struct {
	Username string
	Password string
}

type SignInResponse struct {
	UserUuid uuid.UUID
	SessionToken uuid.UUID
}

type SignOutRequest struct {
	SessionToken uuid.UUID
}

type SignOutResponse struct {
}

type CreateQuestionRequest struct {
	Title string
	Description string
}

type CreateQuestionResponse struct {
}

type GetQuestionsRequest struct {
}

type GetQuestionsResponse struct {
	Questions []Question
}

type DeleteQuestionRequest struct {
	QuestionUuid uuid.UUID
}

type DeleteQuestionResponse struct {
}