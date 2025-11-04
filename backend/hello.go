package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

type User struct {
	username string `json:"username"`
	email    string `json:"email"`
	password string `json:"password"`
	level    string `json:"level"`
}

var users []User

func main() {
	router := mux.NewRouter()
	router.HandleFunc("/", getUser).Methods("GET")
	router.HandleFunc("/users", createUser).Methods("POST")
	log.Fatal(http.ListenAndServe(":8080", router))
}

func getUser(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(users)
}

func createUser(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "Hello,World!")
}
