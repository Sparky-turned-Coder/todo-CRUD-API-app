// Our ToDo API app can successfully:
// Connect to a local server.
// Add items to the list.
// Remove items from the list.
// Change the status of an item in the list. (Complete: true & false)
// Handles the inevitable 'Data Race' bug problem using sync.Mutex (Mutual Exclusion)

// We have written a fully functional, zero-dependency CRUD API from scratch by hand!

package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"sync"
)

// Todo defines what data a single task holds
type Todo struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}

var todos = []Todo{
	{ID: 1, Title: "Learn Go fundamentals", Completed: true},
	{ID: 2, Title: "Build a To-Do app API", Completed: false},
}

var todosMu sync.Mutex

func main() {
	// 1. Create a router (multiplexer) to handle URL paths
	mux := http.NewServeMux()

	// 2. Define a route and what it does
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "Welcome to your To-Do App API!")
	})

	mux.HandleFunc("GET /todos", func(w http.ResponseWriter, r *http.Request) {
		todosMu.Lock()         // Lock the data while we read it
		defer todosMu.Unlock() // Automatically unlock when this function is finished

		// 3. Tell the browser we are sending JSON data
		w.Header().Set("Content-Type", "application/json")

		// 4. Encode our slice into JSON and stream it directly to the response writer
		json.NewEncoder(w).Encode(todos)
	})

	mux.HandleFunc("POST /todos", func(w http.ResponseWriter, r *http.Request) {
		todosMu.Lock()
		defer todosMu.Unlock()
		// 5. Create a temporary struct to hold the incoming data
		var input struct {
			Title string `json:"title"`
		}

		// 6. Decode the incoming JSON body into our input struct
		err := json.NewDecoder(r.Body).Decode(&input)
		if err != nil || input.Title == "" {
			http.Error(w, "Invalid text payload", http.StatusBadRequest)
			return
		}

		// 7. Create a brand new Todo item
		newTodo := Todo{
			ID:        len(todos) + 1, // Generate a simple next ID
			Title:     input.Title,
			Completed: false,
		}

		// 8. Add it to our "database" slice
		todos = append(todos, newTodo)

		// 9. Respond with the newly created item as confirmation
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated) // Send 201 Status Code
		json.NewEncoder(w).Encode(newTodo)
	})

	mux.HandleFunc("PUT /todos/", func(w http.ResponseWriter, r *http.Request) {
		todosMu.Lock()
		defer todosMu.Unlock()
		// 10. Extract the ID string from the URL path (everything after "/todos/")
		idStr := r.URL.Path[len("/todos/"):]

		// 11. Convert that ID string into a usable number (integer)
		id, err := strconv.Atoi(idStr)
		if err != nil {
			http.Error(w, "Invalid ID number format", http.StatusBadRequest)
			return
		}

		// 12. Define a temporary struct to hold the user's changes
		var input struct {
			Completed bool `json:"completed"`
		}

		// 13. Decode the incoming JSON body
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, "Malformed JSON input", http.StatusBadRequest)
			return
		}

		// 14. Look through our slice to find the matching item
		for i, t := range todos {
			if t.ID == id {
				// Update the completed field in our slice
				todos[i].Completed = input.Completed

				// Send back the updated item as confirmation
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(todos[i])
				return
			}
		}

		// 15. If we looped through everything and found nothing
		http.Error(w, "Task not found", http.StatusNotFound)
	})

	mux.HandleFunc("DELETE /todos/", func(w http.ResponseWriter, r *http.Request) {
		todosMu.Lock()
		defer todosMu.Unlock()
		// 16. Extract the ID string from the URL path
		idStr := r.URL.Path[len("/todos/"):]

		// 17. Convert that ID string into an integer
		id, err := strconv.Atoi(idStr)
		if err != nil {
			http.Error(w, "Invalid ID number format", http.StatusBadRequest)
			return
		}

		// 18. Loop through the slice to find the index of the task
		for i, t := range todos {
			if t.ID == id {
				// 4. Remove the item by slicing out the element at index 'i'
				todos = append(todos[:i], todos[i+1:]...)

				// 19. Send back a 244 No Content status indicating success
				w.WriteHeader(http.StatusNoContent)
				return
			}
		}

		// 20. If the item wasn't found in our loop
		http.Error(w, "Task not found", http.StatusNotFound)
	})

	// 21. Start the server on port 8080
	fmt.Println("Server starting on: 8080 ... ")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
