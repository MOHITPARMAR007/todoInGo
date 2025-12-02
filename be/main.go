package main

import (
	"encoding/json"
	"fmt"
	"io"
	"io/ioutil"
	"net/http"
	"sync"

	"github.com/google/uuid"
)

type Todo struct {
	Id        string `json:"id"`
	Task      string `json:"task"`
	Completed bool   `json:"completed"`
}

type HealthResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

var (
	todos     []Todo
	todoMutex sync.Mutex
)

func genratedRandomId() string {
	return uuid.New().String()
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	health := HealthResponse{
		Status:  "ok",
		Message: "Everything is fine",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(health)
}

func todoHandler(w http.ResponseWriter, r *http.Request) {

	switch r.Method {
	case "GET":
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(todos)

	case "POST":
		var newTodo Todo

		body, err := io.ReadAll(r.Body)
		//fmt.Println(body)
		if err != nil {
			http.Error(w, "Unable to read request body", http.StatusBadRequest)
			return
		}

		err = json.Unmarshal(body, &newTodo)
		if err != nil || newTodo.Task == "" {
			http.Error(w, "no inputs found", http.StatusBadRequest)
			return
		}

		newTodo.Id = genratedRandomId()

		todoMutex.Lock()
		todos = append(todos, newTodo)
		todoMutex.Unlock()

		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(newTodo)

	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}
func todoByIdHandler(w http.ResponseWriter, r *http.Request) {

	id := r.URL.Path[len("/todos/"):]
	todoMutex.Lock()
	defer todoMutex.Unlock()

	for i, todo := range todos {
		if todo.Id == id {
			switch r.Method {

			case "GET":
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(todo)

			case "PUT":
				var updatedTodo Todo
				body, err := ioutil.ReadAll(r.Body)
				if err != nil {
					http.Error(w, "Unable to read request body", http.StatusBadRequest)
					return
				}

				err = json.Unmarshal(body, &updatedTodo)
				if err != nil || updatedTodo.Task == "" {
					http.Error(w, "Invalid input", http.StatusBadRequest)
					return
				}

				todos[i].Task = updatedTodo.Task
				todos[i].Completed = updatedTodo.Completed

				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(todos[i])

			case "DELETE":
				deletedTodoId := todo.Id
				todos = append(todos[:i], todos[i+1:]...)

				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(map[string]string{
					"message": "Todo with ID " + deletedTodoId + " deleted successfully",
				})

			default:
				http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			}

			return
		}
	}

	http.Error(w, "Todo not found", http.StatusNotFound)
}

func main() {
	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/todos", todoHandler)
	http.HandleFunc("/todos/", todoByIdHandler)

	fmt.Println("app is running on port 3000")

	if err := http.ListenAndServe(":3000", nil); err != nil {
		fmt.Println("error starting the application:", err)
	}
}
