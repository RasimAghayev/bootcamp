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
	handler.HandleFunc("/signup", handleSignUp)
	handler.HandleFunc("/signin", handleSignIn)
	handler.HandleFunc("/signout", handleSignOut)

	handler.HandleFunc("/questions", handleQuestions)
	handler.HandleFunc("/question", handleQuestion)
}


func writeBadRequest(w http.ResponseWriter) {
	w.WriteHeader(http.StatusBadRequest)
	fmt.Fprint(w, "Bad request")
}

func writeFailedRequest(w http.ResponseWriter) {
	w.WriteHeader(http.StatusServiceUnavailable)
	fmt.Fprint(w, "Failed request")
}

func writeCreatedRequest(w http.ResponseWriter) {
	w.WriteHeader(http.StatusCreated)
	fmt.Fprint(w, "Created request")
}

func writeSuccessfulRequest(w http.ResponseWriter) {
	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, "Successful request")
}
