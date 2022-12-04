package handlers

import (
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
}