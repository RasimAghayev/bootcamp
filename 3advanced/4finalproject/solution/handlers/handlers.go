package handlers

import (
	"fmt"
	"log"
	"net/http"
)

var S http.Server

func Serve() {
	var handler http.ServeMux
	handleUsers(&handler)
	S = http.Server{
		Addr:         "", // localhost:80 (host:port)
		Handler:      &handler,
		ReadTimeout:  0,
		WriteTimeout: 0,
	}

	err := S.ListenAndServe()
	if err != nil {
		log.Fatal("Unable to listen and serve")
		return
	}
}

func handleUsers(handler *http.ServeMux) {
	handler.HandleFunc("/questions", handleQuestions)
	handler.HandleFunc("/question", handleQuestion)

	handler.HandleFunc("/answers", handleAnswers)
	handler.HandleFunc("/answer", handleAnswer)
}

func writeResponse(w http.ResponseWriter, status int, response interface{}) {
	w.WriteHeader(status)
	w.Header().Add("Content", "application/json")
	fmt.Fprint(w, response)
}
