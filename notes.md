# A TODO app in Go language

## Step 1: Create a Basic Web Server

First, create an empty __main.go__ file. We will write a tiny server that
listens for web requests on port __8080__ and sends back a text message.

    package main

    import (
        "fmt"
        "log"
        "net/http"
    )

    func main() {
        // 1. Create a router (multiplexer) to handle URL paths
        mux := http.NewServeMux()

        // 2. Define a route and what it does
        mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
            fmt.Fprint(w, "Welcome to your To-Do App API!")
        })

        // 3. Start the server on port 8080
        fmt.Println("Server starting on :8080...")
        log.Fatal(http.ListenAndServe(":8080", mux))
    }
    

__What to notice here:__

* __w http.ResponseWriter:__ This is yoru output channel. Anything you write to
'w' goes back to the user's web browser or client.
* __r *http.Request:__ This holds all the incoming data, like the URL, headers,
and submitted text.
* __http.ListenAndServe:__ This locks the program open and keeps it running so it
can listen for incoming traffic continuously.

__How to Run and Test it__ 

1. Run the app in your terminal:

    go run main.go 

2. Open a second terminal or your web browser and visit:

    http://localhost:8080/

Once you have this running successfully, you have a working web server!

## Step 2: Defining the To-Do Structure

Open your __main.go__ file and this __Todo__ struct type right above your
__main()__ function.

    // Todo defines what data a single tasks holds
    type Todo struct {
        ID        int    `json:"id"`
        Title     string `json:"title"`
        Completed bool   `json:"completed"`
    }

__Why do we write it this way?__What

* __Capital Letters Matter:__ In Go, naming a field with a capital letter (like __ID, Title, Completed__) makes it __exported__ (public). If fields start with lowercase letters, Go's JSON package will ignore them entirely, and your web server won't send any data back to the user.

* __Struct Tags:__ The text inside backticks ( 'json:"id' ) tells Go exactly how
to format the data when converting it to JSON. It ensures that when a web
browser requests a task, it sees lowercase "id" instead of Go's uppercase
"ID".

__Step 3: Create the Storage and Fetch Route__
Open your __main.go__ file. We will add a global slice (Go's version of a
dynamic array) to hold our items, and then create a route to display them.

1. __Add the Global Storage__

Right below your __Todo__ struct, add this slice to hold your tasks:

        // Our fake database
        var todos = []Todo{
            {ID: 1, Title: "Learn Go fundamentals", Completed: true},
            {ID: 2, Title: "Build a To-Do app API", Completed: false},
        }

2. __Create the GET Handler__ 

Inside your __main()__ function, register a new route __GET /todos__ right
below your home route:

        mux.HandleFunc("GET /todos", func(w http.ResponseWriter, r *http.Request) {
            // 1. Tell the browser we are sending JSON data
            w.Header().Set("Content-Type", "application/json")

            // 2. Encode our slice into JSON and stream it directly to the response writer
            json.NewEncoder(w).Encode(todos)
        })

_(Note: You will also need to add "encoding/json"  to your import block at the
top of the file)._

__Test It Out__ 

1. Stop your server in the terminal using __Ctrl + C__
2. Start it again: __go run main.go__
3. Open your browser or use_curl to visit:
    __http://localhost:8080/todos

You should see your raw data beautifully formatted as a JSON array!

## Step 4: Accepting Incoming Data (POST)

To add a new task, we need to handle a __POST__ request, read the JSON sent by
the user, and append it to our __todos__ slice.

Add this new route inside your __main()__ function, right above your
__http.ListenAndServe__ line:

    mux.HandleFunc("POST /todos", func(w http.ResponseWriter, r *http.Request) {
        // 1. Create a temporary struct to hold the incoming data
        var input struct {
            Title string `json:"title"`
        }

        // 2. Decode the incoming JSON body into our input struct
        err := json.NewDecoder(r.Body).Decode(&input)
        if err != nil || input.Title == "" {
            http.Error(w, "Invalid text payload", http.StatusBadRequest)
            return
        }

        // 3. Create a brand new Todo item
        newTodo := Todo{
            ID:        len(todos) + 1, // Generate a simple next ID
            Title:     input.Title,
            Completed: false,
        }

        // 4. Add it to our "database" slice
        todos = append(todos, newTodo)

        // 5. Respond with the newly created item as confirmation
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusCreated) // Send 201 Status Code
        json.NewEncoder(w).Encode(newTodo)
    })

__Why do we write it this way?__

* __r.Body:__ This is a data stream containing the text the user sent to the
server.
* __json.NewDecoder:__ This reads that raw incoming stream and translates it
into a Go structure we can actually use.
* __append(todos, newTodo):__ This grows our dynamic slice by sticking the
new task onto the end of the existing list.

__How to Test It__

Since web browsers can only perfom __GET__ requests easily from the address
bar, we use a terminal command to send a __POST__ request.

1. Restart your server.
2. Open a seperate terminal window and type this command exactly:

        curl -X POST http://localhost:8080/todos -d '{"title": "Mow
        the Lawn"}'

3. Go back to your browser and refresh. You should see the new task listed.

## Step 5: Updating a Task (PUT)

Open your __main.go__ file. Add this new route inside your main() function,
right above your __http.ListenAndServe line:

        mux.HandleFunc("PUT /todos/", func(w http.ResponseWriter, r *http.Request) {
            // 1. Extract the ID string from the URL path (everything after "/todos/")
            idStr := r.URL.Path[len("/todos/"):]
            
            // 2. Convert that ID string into a usable number (integer)
            id, err := strconv.Atoi(idStr)
            if err != nil {
                http.Error(w, "Invalid ID number format", http.StatusBadRequest)
                return
            }

            // 3. Define a temporary struct to hold the user's changes
            var input struct {
                Completed bool `json:"completed"`
            }

            // 4. Decode the incoming JSON body
            if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
                http.Error(w, "Malformed JSON input", http.StatusBadRequest)
                return
            }

            // 5. Look through our slice to find the matching item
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

            // 6. If we looped through everything and found nothing
            http.Error(w, "Task not found", http.StatusNotFound)
        })

*NOTE* Because we are converting a string to a number using *strconv.Atoi*,
you must add "strconv" to your 'import' block at the top of your file.

__Understanding the Loop Pattern__ 

In Go, __for i, t := range todos__ gives you two variables on every loop
iteration:

* i: The index position (0, 1, 2...)
* t: A copy of the value at that position.

Notice that we modify the value using __todos[i].Completed = ...__ instead of
__t.Completed = ...__. This is because modifying __t__ only changes a
temporary copy, whereas modifying __todos[i]__ updates the actual data inside
your slice.

__How to Test It__

1. Save your file and restart your server.
2. Open your secondary terminal window and use __curl__ to mark the second
   task (which starts as __false__) as completed:

        curl -X PUT http://localhost:8080/todos/2 -d
        '{"completed": true}'

3. Refresh your web browser at __http://localhost:8080/todos__

## Step 6: Deleting a Task (DELETE)

Open your __main.go__ file. Add this new route inside your main() function,
right above your __http.ListenAndServe__ line (and completely seperate from
your other routes):

    // === DELETE ROUTE ===
    mux.HandleFunc("DELETE /todos/", func(w http.ResponseWriter, r *http.Request) {
        // 1. Extract the ID string from the URL path
        idStr := r.URL.Path[len("/todos/"):]

        // 2. Convert that ID string into an integer
        id, err := strconv.Atoi(idStr)
        if err != nil {
            http.Error(w, "Invalid ID number format", http.StatusBadRequest)
            return
        }

        // 3. Loop through the slice to find the index of the task
        for i, t := range todos {
            if t.ID == id {
                // 4. Remove the item by slicing out the element at index 'i'
                todos = append(todos[:i], todos[i+1:]...)

                // 5. Send back a 244 No Content status indicating success
                w.WriteHeader(http.StatusNoContent)
                return
            }
        }

        // 6. If the item wasn't found in our loop
        http.Error(w, "Task not found", http.StatusNotFound)
    })

__Understanding the Delete Slice Trick__

Go slices do not have a built-in *.remove()* method. Instead, we use this
specific syntax to cut an item out:

    todos = append(todos[:i], todos[i+1:] ... )

* __todos[:i]__: This takes everything from the start of the list _up_ to (but
excluding) our target index *i*.
* __todos[i+1:] ...__: This takes everything *after* our target index to the
end of the list. The ... is the "variadic unpacker" tool that merges those
individual elements cleantly back into the first slice.

## Step 7: A bug called Data Race (one of the most common bugs in web servers)

__The Problem: Web Servers Are Multi-Threaded__

In Go, every single incoming web request is automatically handled on its own
independent background thread (called a __goroutine__).

If Alice tries to add a task (POST) at the exact same fraction of a second that
Bob is trying to view the list (GET), both threads will try to read and write
to your global *todos* slice at the exact same time.

Because Go slices are not thread-safe, this simultaneous access causes __data
corruption__ and will eventually cause your entire application to crash with a
fatal error.

__The Solution: sync.Mutex__

To fix this, we use a __Mutex__ (short for __Mutual Exclusion__). Think of a
Mutex like a bathroom key at a coffee shop. Only one thread can hold the key
to access the data. Everyone else has to wait in line until the key is
returned.

Let's implement this safely in your code.

__1. Add the Mutex to your imports__

Make sure "sync" is included in your imports at the top of main.go:

    import (
        "encoding/json"
        "fmt"
        "log"
        "net/http"
        "strconv"
        "sync" // <--- Add this
    )

__2. Create the Mutex Variable__

Right below your *todos* slice, add a global mutex variable:

    var todosMu sync.Mutex

__3. Protect Your Routes__

Now, you need to lock the mutex at the start of any route that reads or
writes to the *todos* slice, and unlock it when that route is done.

Update your __GET /todos__ handler to look like this:

    mux.HandleFunc("GET /todos", func(w http.ResponseWriter, r *http.Request) {
        todosMu.Lock()         // Lock the data while we read it
        defer todosMu.Unlock() // Automatically unlock when this function finished

        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(todos)
    })

*NOTE: __defer__ is a special Go keyword that tells the program: "No matter
what happens, run this unlock command at the very last second right before
this function exits."
mux.HandleFunc("GET /todos", func(w http.ResponseWriter, r *http.Request) {
	todosMu.Lock()         // Lock the data while we read it
	defer todosMu.Unlock() // Automatically unlock when this function finished

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(todos)
})
_Your Next Step__

To fully protect the application, we need to apply this exact same locking
pattern to the POST, PUT, and DELETE routes.

Try updating your __POST /todos__ route with __todosMu.Lock()__ and __defer
todosMu.Unlock(). 



