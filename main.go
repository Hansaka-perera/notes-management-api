package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
)

// This code tells Go that our program belongs to the main package, which means it is an executable
// application that can run directly. The import statement allows us to use existing Go packages instead
// of writing everything ourselves. encoding/json helps our application convert data between JSON
// and Go structures, which is important when receiving data from Postman or sending responses back.
// fmt helps us print messages, display information and format text. log helps us record application
// messages and report errors, such as when our server fails to start. net/http provides the tools to
// create an HTTP server, receive requests, handle routes and send responses to clients. strconv helps
// convert values between strings and numbers, for example converting the URL ID "5" into the integer 5.
//  Finally, strings provides tools for working with text, such as removing /notes/ from a URL using
// strings.TrimPrefix(). Together, these packages provide the basic functionality needed to build
// our Go Notes Management API without installing any external libraries.

type Note struct {
	ID      int    `json:"id"`
	Title   string `json:"title"`
	Content string `json:"content"`
}

// In Go, a struct is a way to create your own data type by grouping multiple related values together. In our Notes Management API, we need to store information about each note, such as its ID, title and content, so we create a structure called Note using the type keyword followed by the structure name and the struct keyword. Inside the structure, we define three fields: ID, which uses the int data type because note IDs are whole numbers; Title, which uses the string data type because a note title contains text; and Content, which also uses string because the note's content is written text. The text inside backticks, such as `json:"id"`, is called a struct tag. It tells Go's JSON package what name to use when converting the Go fields into JSON or reading JSON into a Go structure. For example, the Go field ID becomes "id" in JSON, Title becomes "title", and Content becomes "content". We use this structure because every note should follow the same format, making it easier to create, store, update, retrieve and send notes through our API. Without this structure, we would need to manage each note's ID, title and content separately, which would make our code harder to organise and maintain.

// Temporary in-memory storage
var notes = []Note{
	{ID: 1, Title: "Go Basics", Content: "Learning Go"},
	{ID: 2, Title: "Backend Learning", Content: "Learning APIs"},
	{ID: 3, Title: "My First API", Content: "Building a project"},
}

var nextID = 4

// In this section, we create a variable called notes to store multiple notes while our Go application is running. The var keyword declares a variable, and notes is the variable name. The []Note means that this variable is a slice of Note structures, which allows us to store multiple notes in one collection. A slice is a flexible collection in Go that can grow or shrink as we add or remove elements. We use []Note because our application needs to manage many notes rather than just one. The curly braces {} contain the initial notes that we want to store when the application starts. Each note uses the Note structure we created earlier: ID represents the unique identification number, Title stores the note title, and Content stores the note text. For example, the first note has ID 1, title "Go Basics" and content "Learning Go". The second and third entries follow the same structure. The comment // Temporary in-memory storage explains that these notes are stored temporarily in the computer's memory (RAM), not in a database or permanent file. This means the notes remain available while the server is running, but they disappear when the application stops or restarts. Finally, var nextID = 4 creates another variable that controls the next ID assigned to a newly created note. We set it to 4 because our initial notes already use IDs 1, 2 and 3. When a new note is created, the application can assign the current nextID to that note and increase the variable by one using nextID++, ensuring that each newly created note receives a different ID.

// Example: Adding a new note

// note.ID = nextID
// nextID++
// notes = append(notes, note)

// If nextID is currently 4, the new note receives ID 4, nextID++ changes the next available ID to 5, and append() adds the new note to the notes slice.
// Important: In-memory storage is useful for learning and testing CRUD operations, but it is not suitable for permanent data storage because the information is lost when the application restarts.

func homeHandler(w http.ResponseWriter, r *http.Request) {

	switch r.Method {

	// In this section, we create a function called homeHandler that is responsible for handling incoming HTTP requests from clients such as web browsers or Postman. The func keyword tells Go that we are defining a function, and homeHandler is the name of that function. The two parameters inside the parentheses provide the information and tools needed to handle an HTTP request: w http.ResponseWriter is used to send a response back to the client, such as JSON data, a success message or an error message, while r *http.Request contains information about the incoming request, including the HTTP method, URL path, headers and request body. The * symbol before http.Request means that r is a pointer to a request object, allowing the function to access the original request information without copying the entire structure. Inside the function, we use switch r.Method to check which HTTP method the client used when sending the request. A switch statement allows Go to compare a value against multiple possible cases and execute the matching block of code. For example, if the client sends a GET request, the application can execute the code for retrieving notes; if the client sends a POST request, it can execute the code for creating a new note; if the client sends a PUT request, it can update an existing note; and if the client sends a DELETE request, it can remove a note. We use this function and switch statement because our Notes Management API needs one place to receive HTTP requests and decide what action should happen based on the client's requested operation.

	// The func keyword defines a function, and homeHandler is the function's name. The w parameter has the type http.ResponseWriter, which provides the ability to send responses back to the client. The r parameter has the type *http.Request, which contains information about the incoming HTTP request, such as its method, URL, headers and body. The asterisk (*) indicates that r is a pointer to an HTTP request. Inside the function, switch r.Method checks which HTTP method the client used. The switch statement allows the program to choose different actions depending on the request method, such as GET for retrieving notes, POST for creating notes, PUT for updating notes and DELETE for removing notes. We use this function to organise HTTP request handling in one place, making our API easier to understand and maintain.

	// GET: Get all notes or one note
	case http.MethodGet:

		// The case keyword defines one possible condition inside a switch statement, while http.MethodGet is a predefined constant from Go's net/http package that represents the HTTP GET method. When a client, such as Postman or a web browser, sends a GET request to our Notes API, Go checks the request method using switch r.Method and executes the code inside this GET case if the method matches. We use GET requests when we want to retrieve or read information from the server without creating, updating or deleting data. In our Notes Management API, a GET request allows clients to retrieve all available notes or request a specific note using its ID. For example, GET /notes retrieves all notes, while GET /notes/2 retrieves only the note with ID 2. This separates the reading operation from other API operations and helps our application handle different HTTP requests correctly.

		// Get all notes
		if r.URL.Path == "/notes" {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(notes)
			return
		}

		// This section is responsible for retrieving all notes stored in our Notes Management API. The comment // Get all notes describes the purpose of this code, while the if statement checks whether the requested URL path is exactly /notes using r.URL.Path. For example, when a client sends a GET request to http://localhost:8080/notes, the condition becomes true and the code inside the if block executes. The w.Header().Set("Content-Type", "application/json") line sets the response header to tell the client that the server is sending JSON data, so applications such as Postman can identify the response format correctly. The json.NewEncoder(w).Encode(notes) line converts the notes slice, which contains all the stored Go Note structures, into JSON and writes that data into the HTTP response so the client can see all available notes. Finally, the return statement immediately stops the current handler function after sending the response, preventing the program from continuing into the code responsible for retrieving a single note. We use this section to allow clients to retrieve the complete collection of notes through one GET endpoint without changing or deleting any stored information.

		// Get one note
		if !strings.HasPrefix(r.URL.Path, "/notes/") {
			http.NotFound(w, r)
			return
		}

		// This section checks whether the incoming URL is correctly formatted for retrieving a single note by its ID. The comment // Get one note describes the purpose of this code, while r.URL.Path accesses the path portion of the incoming request URL. The strings.HasPrefix() function checks whether that path starts with the text "/notes/". For example, if a client sends a GET request to /notes/2, the function returns true because the URL starts with /notes/, meaning it has the expected format for a single-note request. However, if the client sends a request to /products/2, the function returns false because the path does not start with /notes/. The exclamation mark (!) reverses the result, so !strings.HasPrefix() means the condition becomes true when the URL does not start with /notes/. In that situation, http.NotFound(w, r) sends an HTTP 404 Not Found response to the client, indicating that the requested URL was not found, and return immediately stops the handler function so no further code is executed. We use this check to ensure that requests for individual notes follow the expected URL format before attempting to extract and process the note ID.

		idText := strings.TrimPrefix(r.URL.Path, "/notes/")

		// 		This line extracts the note ID from the URL by removing the "/notes/" prefix from the request path. The idText variable stores the result as a string, and the := operator declares this variable and automatically determines its data type from the assigned value. The r.URL.Path expression accesses the path of the incoming HTTP request; for example, if the client sends a GET request to /notes/5, the path will be "/notes/5". We then use strings.TrimPrefix() from Go's strings package to remove "/notes/" from the beginning of that path, leaving only "5". The first argument is the original text that we want to process, and the second argument is the prefix that we want to remove. We store the remaining value in idText because our application needs to identify which note the client wants to retrieve, update or delete. At this stage, the ID is still a string rather than an integer, so we will convert it into an integer using strconv.Atoi() in the next step.

		// Example: /notes/5 → strings.TrimPrefix() → "5".

		id, err := strconv.Atoi(idText)
		if err != nil || id < 1 {
			http.Error(w, "Invalid note ID", http.StatusBadRequest)
			return
		}

		// 		This section converts the note ID extracted from the URL into an integer and checks whether it is valid before the application continues. The strconv.Atoi() function from Go's strconv package converts a string into an integer, because the ID extracted from a URL is initially stored as text. For example, if idText contains "5", strconv.Atoi(idText) converts it into the integer 5 and returns two values: id, which stores the converted number, and err, which indicates whether the conversion was successful. The if statement then checks two conditions using the || operator, which means OR. The first condition, err != nil, checks whether the conversion failed; for example, if the URL contains /notes/abc, Go cannot convert "abc" into an integer, so an error is returned. The second condition, id < 1, checks whether the converted ID is less than 1, preventing invalid values such as zero and negative numbers from being accepted. If either condition is true, http.Error() sends an error message called "Invalid note ID" to the client with the HTTP status code 400 Bad Request, and return immediately stops the handler function. We use this validation to make sure the note ID is a valid positive integer before searching for the requested note.

		// Example: /notes/5 becomes integer 5 and passes validation, while /notes/abc, /notes/0 and /notes/-2 are rejected.

		for _, note := range notes {
			if note.ID == id {
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(note)
				return
			}
		}

		// 		This section searches through the notes slice to find a specific note that matches the ID provided in the URL. We use a for loop with range because a slice can contain multiple notes, and we need to check each note until we find the one we want. In for _, note := range notes, the range notes expression goes through every note in the slice one by one, the underscore (_) ignores the current item's position or index because we don't need it, and the variable note represents the current Note structure being checked. Inside the loop, if note.ID == id compares the ID of the current note with the ID extracted from the URL; the == operator checks whether both values are equal. For example, if the client requests /notes/2, the loop checks the first note with ID 1, then the second note with ID 2, and finds a match. Once a matching note is found, w.Header().Set("Content-Type", "application/json") tells the client that the response contains JSON data, while json.NewEncoder(w).Encode(note) converts the matching Go Note structure into JSON and sends it back to the client. Finally, return immediately stops the handler function because the requested note has already been found and returned. We use this loop to retrieve one specific note from the collection without returning all the other notes.

		// Example: If the client requests /notes/2, the loop finds the note with ID 2 and returns only that note as JSON.

		http.Error(w, "Note not found", http.StatusNotFound)

		// This line handles the situation where the requested note does not exist in our Notes Management API. Before reaching this line, the application searches through the notes slice using a for loop and checks whether any note has an ID matching the ID provided in the URL. If a matching note is found, the application returns that note as JSON and stops the handler using return, so this error line is not executed. However, if the loop finishes without finding a matching note, the application reaches http.Error(), which sends an error response to the client. The first argument, w, provides access to the HTTP response, the second argument, "Note not found", is the error message displayed to the client, and http.StatusNotFound represents the HTTP status code 404 Not Found. For example, if a client requests GET /notes/99 but there is no note with ID 99, the server responds with a 404 error instead of returning an empty or incorrect note. We use this response to clearly inform the client that the requested resource does not exist.

		// Example: GET /notes/99 → 404 Not Found → "Note not found".

	// POST: Create a new note
	case http.MethodPost:

		if r.URL.Path != "/notes" {
			http.NotFound(w, r)
			return
		}

		// This section checks whether the incoming request uses the correct URL path for creating a new note in our Notes Management API. The if statement checks a condition, while r.URL.Path retrieves the path portion of the incoming request URL. The != operator means "not equal to", so r.URL.Path != "/notes" checks whether the requested path is different from /notes. For example, when a client sends a POST request to /notes, the condition is false because the URL path matches the expected path, allowing the application to continue executing the code that creates a new note. However, if the client sends a POST request to /products or /notes/5, the condition becomes true because those paths do not match /notes. In that situation, http.NotFound(w, r) sends an HTTP 404 Not Found response to the client, and return immediately stops the handler function so that no note is created using an incorrect URL. We use this check to ensure that the POST operation is performed only through the correct /notes endpoint, keeping our API routes organised and preventing requests to unintended paths from creating notes.

		var note Note

		err := json.NewDecoder(r.Body).Decode(&note)
		if err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}

		note.ID = nextID
		nextID++

		notes = append(notes, note)

		// This section is responsible for receiving information from the client, converting the incoming JSON data into a Go Note structure, assigning a unique ID and adding the new note to our application's storage. First, var note Note creates a variable named note using our previously defined Note structure, which contains the ID, title and content fields. The json.NewDecoder(r.Body).Decode(&note) expression reads the JSON data sent by the client in the HTTP request body and converts it into the Go note variable; here, r.Body contains the incoming request data, json.NewDecoder() creates a JSON decoder, and Decode(&note) stores the decoded information in the variable using its memory address. The err variable receives any error that occurs during decoding, and the if err != nil condition checks whether the JSON data could not be decoded correctly. If an error occurs, http.Error() sends an "Invalid JSON" message with the HTTP status code 400 Bad Request, and return stops the handler so invalid data is not added to storage. After successful decoding, note.ID = nextID assigns the next available ID to the new note, while nextID++ increases the counter by one so the next note receives a different ID. Finally, notes = append(notes, note) adds the newly created note to the existing notes slice, allowing the application to store and retrieve it while the server is running. We use this process because a REST API needs to receive client data, validate that it can be read, assign an identifier and store the new resource.

		// Example

		// If Postman sends this JSON:

		// 		{
		//     "title": "Learning Go",
		//     "content": "My first API project"
		// }

		// And nextID is currently 4, the application creates:

		// 		{
		//     "id": 4,
		//     "title": "Learning Go",
		//     "content": "My first API project"
		// }

		// Important: This code checks whether the JSON can be decoded, but it does not yet validate whether the title or content is empty. Also, the new note is stored in memory, so it will disappear when the server restarts.

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(note)

		// This section sends a response back to the client after a new note has been successfully created in our Notes Management API. First, w.Header().Set("Content-Type", "application/json") sets the HTTP response header to tell the client that the server is returning data in JSON format, allowing applications such as Postman to recognise and display the response correctly. Next, w.WriteHeader(http.StatusCreated) sends the HTTP status code 201 Created, which tells the client that the server has successfully created a new resource. We use http.StatusCreated instead of the usual 200 OK because the purpose of this POST request is to create a new note. Finally, json.NewEncoder(w).Encode(note) converts the newly created Go Note structure into JSON and writes it into the HTTP response, allowing the client to see the note's ID, title and content. For example, if a client creates a note with the title "Learning Go" and the content "My first API project", the server responds with status 201 Created and returns the complete note as JSON. We use these three operations to confirm that the note was successfully created and provide the client with the details of the newly created resource.

	// PUT: Update an existing note
	case http.MethodPut:

		if !strings.HasPrefix(r.URL.Path, "/notes/") {
			http.NotFound(w, r)
			return
		}

		idText := strings.TrimPrefix(r.URL.Path, "/notes/")

		// 		This section prepares our Notes Management API to update an existing note using the HTTP PUT method. The case http.MethodPut: statement tells Go to execute this block when a client sends a PUT request, which is commonly used to update an existing resource. For example, if a client wants to update the note with ID 2, it sends a request to /notes/2. Before processing the update, strings.HasPrefix(r.URL.Path, "/notes/") checks whether the requested URL path begins with /notes/, ensuring that the request follows the expected format for an individual note. The exclamation mark (!) reverses the condition, meaning the if block executes when the URL does not start with /notes/. If the URL is incorrect, http.NotFound(w, r) sends a 404 Not Found response to the client, and return stops the handler function to prevent further processing. If the URL is valid, the application continues to strings.TrimPrefix(r.URL.Path, "/notes/"), which removes /notes/ from the beginning of the URL path and stores the remaining value in the idText variable. For example, when the client sends /notes/2, idText receives "2". We need this ID because the application must identify which existing note the client wants to update before processing the new information.

		// Example: PUT /notes/2 → Check URL format → Remove /notes/ → Extract "2" → Continue with the update process.

		id, err := strconv.Atoi(idText)
		if err != nil || id < 1 {
			http.Error(w, "Invalid note ID", http.StatusBadRequest)
			return
		}

		// 		This section converts the note ID extracted from the URL into an integer and checks whether it is valid before updating an existing note. The strconv.Atoi(idText) function converts the string stored in idText into an integer because URL values are initially read as text, while our Note structure uses an integer for its ID field. For example, if the client sends a PUT request to /notes/2, the idText variable contains "2", and strconv.Atoi() converts it into the integer 2. The function returns two values: id, which stores the converted integer, and err, which contains information about whether the conversion was successful. The if err != nil || id < 1 condition checks two possible problems: err != nil means the ID could not be converted into a number, such as when the URL contains /notes/abc, while id < 1 checks whether the converted ID is zero or a negative number. The || operator means OR, so the condition becomes true if either problem occurs. When that happens, http.Error() sends an "Invalid note ID" message with the HTTP status code 400 Bad Request, and return immediately stops the handler function to prevent an invalid update operation. We use this validation to ensure that the API receives a valid positive integer before searching for the note that needs to be updated.

		// Example: /notes/2 produces integer 2 and passes validation, while /notes/abc, /notes/0 and /notes/-2 are rejected.

		var updatedNote Note

		err = json.NewDecoder(r.Body).Decode(&updatedNote)
		if err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}

		// 		This section receives the new information that the client wants to use when updating an existing note in our Notes Management API. First, var updatedNote Note creates a variable named updatedNote using our previously defined Note structure, which contains the ID, title and content fields. We use a separate variable called updatedNote to temporarily hold the new information without immediately changing the original note stored in our notes slice. Next, json.NewDecoder(r.Body).Decode(&updatedNote) reads the JSON data sent by the client in the HTTP request body and converts it into the Go updatedNote structure. Here, r.Body contains the incoming request data, json.NewDecoder() creates a JSON decoder, and Decode(&updatedNote) places the decoded information into the variable using its memory address. The err variable stores any error that occurs during the decoding process, while if err != nil checks whether the JSON could not be decoded correctly. If an error occurs, http.Error() sends an "Invalid JSON" message with the HTTP status code 400 Bad Request, and return immediately stops the handler function so invalid data is not used to update the note. If decoding succeeds, the application can continue to search for the existing note and replace its title and content with the newly received values. We use this process because a PUT request needs to receive the updated information from the client before changing the existing resource.

		// Example: When Postman sends a PUT request to /notes/2 with the following JSON, the information is decoded into updatedNote:

		// 		{
		//     "title": "Go Backend Development",
		//     "content": "Learning REST APIs"
		// }

		// Important: This code only receives and decodes the new information. It does not update the original note yet; that happens in the next section using the notes slice.

		for i, note := range notes {
			if note.ID == id {

				notes[i].Title = updatedNote.Title
				notes[i].Content = updatedNote.Content

				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(notes[i])
				return
			}
		}

		http.Error(w, "Note not found", http.StatusNotFound)

		// 		This section searches through the notes slice to find an existing note with an ID that matches the ID provided in the PUT request, updates its title and content, and sends the updated note back to the client as a JSON response. The for i, note := range notes statement uses a for loop with range to visit every note in the slice, where i represents the position (index) of the current note and note represents the current Note structure being checked. We need i because we want to modify the original note stored inside the notes slice, not just a temporary copy of it. Inside the loop, if note.ID == id compares the current note's ID with the ID extracted from the URL using the == operator, which checks whether both values are equal. For example, if the client sends PUT /notes/2, the loop searches through the notes until it finds the note with ID 2. Once a matching note is found, notes[i].Title = updatedNote.Title replaces the existing title with the new title received from the client, while notes[i].Content = updatedNote.Content replaces the existing content with the new content. We use notes[i] rather than note because note is a copy of the slice element, while notes[i] accesses the actual element stored in the slice. After updating the note, w.Header().Set("Content-Type", "application/json") tells the client that the response contains JSON data, and json.NewEncoder(w).Encode(notes[i]) converts the updated note into JSON and sends it back to the client. The return statement immediately stops the handler function after the successful update so the remaining code does not execute. If the loop finishes without finding a matching ID, http.Error(w, "Note not found", http.StatusNotFound) sends a 404 Not Found response to inform the client that the requested note does not exist. We use this process to locate and modify an existing note without creating a duplicate or changing its ID.

		// Example: If the client sends PUT /notes/2 with a new title and content, the API finds note 2, updates its information, and returns the updated note as JSON. If note 2 does not exist, the API returns 404 Not Found.

	// DELETE: Delete a note
	case http.MethodDelete:

		if !strings.HasPrefix(r.URL.Path, "/notes/") {
			http.NotFound(w, r)
			return
		}

		// 		This section checks whether the incoming HTTP DELETE request uses the correct URL path before attempting to delete a note from our Notes Management API. The r.URL.Path expression retrieves the path portion of the incoming request URL, while strings.HasPrefix() checks whether that path starts with the text "/notes/". The exclamation mark (!) reverses the result of the check, meaning !strings.HasPrefix() becomes true when the URL does not begin with "/notes/". For example, if a client sends a DELETE request to /notes/2, the path starts with "/notes/", so the condition is false and the application continues to the next part of the code to extract the note ID and delete the requested note. However, if the client sends a request to /products/2, the condition becomes true because the path does not start with "/notes/". In that situation, http.NotFound(w, r) sends an HTTP 404 Not Found response to the client, and return immediately stops the handler function so the application does not continue with an incorrect deletion request. We use this check to ensure that the DELETE operation is performed only through the expected /notes/{id} URL format, helping our API identify the correct resource before attempting to remove it.

		// Example: DELETE /notes/2 passes the URL check, while DELETE /products/2 receives a 404 Not Found response.

		idText := strings.TrimPrefix(r.URL.Path, "/notes/")

		// 		This line extracts the note ID from the URL when a client wants to delete a specific note from our Notes Management API. The r.URL.Path expression retrieves the path portion of the incoming HTTP request URL, while strings.TrimPrefix() removes the specified text from the beginning of that path. The first argument, r.URL.Path, is the original URL path, and the second argument, "/notes/", is the prefix we want to remove. The idText variable stores the remaining value as a string because information extracted from a URL is initially treated as text. For example, when a client sends a DELETE request to /notes/3, strings.TrimPrefix() removes /notes/ and leaves "3", which is stored in idText. We need this extracted ID because the application must identify exactly which note the client wants to delete before searching through the notes slice. This line only extracts the ID; it does not delete anything yet. In the next step, we convert the extracted string into an integer using strconv.Atoi() so it can be compared with the integer IDs stored in our Note structures.

		// Example: DELETE /notes/3 → Remove /notes/ → Extract "3" → Prepare to find note ID 3.

		id, err := strconv.Atoi(idText)
		if err != nil || id < 1 {
			http.Error(w, "Invalid note ID", http.StatusBadRequest)
			return
		}

		//This section converts the note ID extracted from the URL into an integer and checks whether it is valid before deleting a note from our Notes Management API. The strconv.Atoi(idText) function from Go's strconv package converts the string stored in idText into an integer because URL values are initially treated as text, while the ID field in our Note structure uses the int data type. For example, if a client sends a DELETE request to /notes/3, the idText variable contains "3", and strconv.Atoi() converts it into the integer 3. The function returns two values: id, which stores the converted number, and err, which indicates whether the conversion was successful. The if err != nil || id < 1 condition checks whether the conversion failed or whether the ID is less than 1. The || operator means OR, so if either condition is true, the application executes the error-handling code. For example, /notes/abc causes a conversion error, while /notes/0 and /notes/-2 contain invalid IDs because they are not positive numbers. In these situations, http.Error() sends an "Invalid note ID" message with the HTTP status code 400 Bad Request, and return immediately stops the handler function to prevent an invalid deletion operation. We use this validation to ensure that the API receives a valid positive integer before searching for the note that needs to be deleted.

		// Example: /notes/3 becomes integer 3 and passes validation, while /notes/abc, /notes/0 and /notes/-2 are rejected.

		for i, note := range notes {
			if note.ID == id {

				notes = append(notes[:i], notes[i+1:]...)

				fmt.Fprintln(w, "Note deleted successfully")
				return
			}
		}

		// This code searches through the notes slice to find and delete a note using its ID. The for i, note := range notes loop goes through every note in the slice, where i represents the current note's index (position) and note represents the current note's data. The if note.ID == id condition checks whether the current note's ID matches the ID requested by the user. When a match is found, notes[:i] creates a slice containing all elements before the matching note, while notes[i+1:] creates another slice containing all elements after it. The append() function joins these two parts together, effectively removing the matching note from the original slice. The three dots (...) expand the second slice so its elements can be added individually. For example, if the slice contains notes with IDs 1, 2, 3 and the user deletes ID 2, the updated slice will contain only IDs 1 and 3. Next, fmt.Fprintln(w, "Note deleted successfully") sends a success message to the HTTP response, and return immediately stops the handler because the deletion is complete.

		http.Error(w, "Note not found", http.StatusNotFound)

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}

	// This code handles two situations where the API cannot complete the requested operation. The first line, http.Error(w, "Note not found", http.StatusNotFound), sends an error response when the API cannot find a note with the requested ID. Here, w is the HTTP response writer, "Note not found" is the message sent to the client, and http.StatusNotFound represents the HTTP status code 404, which means the requested resource does not exist. The default section belongs to the switch r.Method statement and runs when the incoming HTTP request uses a method that the API does not support, such as PATCH or OPTIONS. The line http.Error(w, "Method not allowed", http.StatusMethodNotAllowed) sends an error message with HTTP status code 405, meaning the requested HTTP method is not allowed by this API. These responses help clients understand why their requests could not be completed instead of leaving them without a clear explanation.
}

func main() {

	http.HandleFunc("/", homeHandler)

	fmt.Println("Notes API running at http://localhost:8080")

	log.Fatal(http.ListenAndServe(":8080", nil))
}

// The `main()` function is the starting point of a Go application, which means Go executes this function when you run the program. The line `http.HandleFunc("/", homeHandler)` registers `homeHandler` as the function responsible for handling incoming HTTP requests. The `/` is the URL path pattern, so requests to paths such as `/notes` and `/notes/1` are handled by this function. Next, `fmt.Println("Notes API running at http://localhost:8080")` displays a message in the terminal to let you know that the API is starting at the specified address. The most important line is `log.Fatal(http.ListenAndServe(":8080", nil))`. The `http.ListenAndServe()` function starts an HTTP server and listens for incoming requests on port `8080`. The `":8080"` value tells the server which port to use, while `nil` tells Go to use the default HTTP request handler registered with `http.HandleFunc()`. The `log.Fatal()` function reports an error and stops the program if the server cannot start or encounters a fatal error. Once the server is running, you can open `http://localhost:8080/notes` in your browser or send requests using Postman to test your Notes API.
