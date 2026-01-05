package main

import (
	"log"
	"net/http"

	"github.com/utpal74/my-todos/internal/controller/todo"
	myhttphandler "github.com/utpal74/my-todos/internal/handler/http"
	"github.com/utpal74/my-todos/internal/repository/memory"
)

func main() {
	repo := memory.New()
	ctrl := todo.New(repo)
	handler := myhttphandler.New(ctrl)

	http.HandleFunc("/list", handler.ListHandler)
	http.HandleFunc("/save", handler.SaveHandler)
	http.HandleFunc("/tasks/", handler.DeleteHandler)

	log.Printf("server started at port 8080")
	http.ListenAndServe(":8080", nil)
}
