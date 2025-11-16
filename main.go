package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/gorilla/sessions"
	"github.com/gorilla/websocket"
	"golang.org/x/crypto/bcrypt"
	internal "piedpiper.com/go-web-demo/internal/service"
)

var (
	key      = []byte("super-secret-key")
	store    = sessions.NewCookieStore(key)
	upgrader = websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
	}
)

type User struct {
	Firstname string `json:"firstname"`
	Lastname  string `json:"lastname"`
	Age       int    `json:"age"`
}

func secret(writer http.ResponseWriter, request *http.Request) {
	session, _ := store.Get(request, "cookie-name")

	if auth, ok := session.Values["authenticated"].(bool); !ok || !auth {
		http.Error(writer, "Forbidden", http.StatusForbidden)
		return
	}
	fmt.Fprintln(writer, "Secret message")
}

func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 14)
	return string(bytes), err
}

func CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

func login(writer http.ResponseWriter, request *http.Request) {
	session, _ := store.Get(request, "cookie-name")
	// authentication here
	// For this demo, will skip have the user auto-logged-in

	// set user as authenticated
	session.Values["authenticated"] = true
	session.Save(request, writer)
}

func logout(writer http.ResponseWriter, request *http.Request) {
	session, _ := store.Get(request, "cookie-name")

	// revoke user's auth
	session.Values["authenticated"] = false
	session.Save(request, writer)
}

type Todo struct {
	Title string
	Done  bool
}

type TodoPageData struct {
	PageTitle string
	Todos     []Todo
}

type ContactDetails struct {
	Email   string
	Subject string
	Message string
}

func hello(writer http.ResponseWriter, request *http.Request) {
	fmt.Fprintf(writer, "Hello, you've request: %s\n", request.URL.Path)
}

func logging(handlerFunc http.HandlerFunc) http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		log.Println(request.URL.Path)
		handlerFunc(writer, request)
	}
}

func main() {
	router := mux.NewRouter()
	client := internal.CreateDBClient()
	fs := http.FileServer(http.Dir("assets/"))
	pathPrefix := "/assets/"
	router.PathPrefix(pathPrefix).Handler(http.StripPrefix(pathPrefix, fs))
	//router.Handle("/static/", http.StripPrefix("/static/", fs))
	router.HandleFunc("/books/{title}/page/{page}", func(writer http.ResponseWriter, request *http.Request) {
		vars := mux.Vars(request)
		title := vars["title"]
		page := vars["page"]

		fmt.Fprintf(writer, "You've requested the book: %s on page %s\n", title, page)
	})
	http.HandleFunc("/", logging(hello))
	tmpl := template.Must(template.ParseFiles("templates/example_template.html"))
	router.HandleFunc("/todo", func(writer http.ResponseWriter, request *http.Request) {
		data := TodoPageData{
			PageTitle: "My to do list",
			Todos: []Todo{
				{Title: "Learn Go", Done: true},
				{Title: "Write web app", Done: false},
				{Title: "Stack paper to the ceiling", Done: false},
				{Title: "Ride on 24 inch chrome", Done: false},
			},
		}
		tmpl.Execute(writer, data)
	})
	form_tmpl := template.Must(template.ParseFiles("templates/forms.html"))
	router.HandleFunc("/form", func(writer http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodPost {
			form_tmpl.Execute(writer, nil)
			return
		}
		details := ContactDetails{
			Email:   request.FormValue("email"),
			Subject: request.FormValue("subject"),
			Message: request.FormValue("message"),
		}

		fmt.Printf("Details => Email: %v, subject: `%v`, message: `%v`\n", details.Email, details.Subject, details.Message)
		form_tmpl.Execute(writer, struct{ Success bool }{true})
	})
	router.HandleFunc("/dynamo", func(writer http.ResponseWriter, request *http.Request) {
		output, err := client.ListTables()
		if err != nil {
			fmt.Fprintf(writer, "Failed to read tables with error %v\n", err)
			return
		}
		fmt.Fprintf(writer, "Tables: %v\n", output)
	})

	router.HandleFunc("/secret", secret)
	router.HandleFunc("/login", login)
	router.HandleFunc("/logout", logout)

	router.HandleFunc("/decode", func(writer http.ResponseWriter, request *http.Request) {
		var user User
		json.NewDecoder(request.Body).Decode(&user)

		fmt.Fprintf(writer, "%s %s is %d years old", user.Firstname, user.Lastname, user.Age)
	})

	router.HandleFunc("/encode", func(writer http.ResponseWriter, request *http.Request) {
		user := User{
			Firstname: "sljdf",
			Lastname:  "erw",
			Age:       108,
		}

		json.NewEncoder(writer).Encode(user)
	})

	router.HandleFunc("/echo", func(writer http.ResponseWriter, request *http.Request) {
		conn, _ := upgrader.Upgrade(writer, request, nil) // ignore error for simplicity

		for {
			// Read message from browser
			msgType, msg, err := conn.ReadMessage()
			if err != nil {
				return
			}
			// Print message to console
			fmt.Printf("%s sent: %s\n", conn.RemoteAddr(), string(msg))

			// Write message back to browser
			if err = conn.WriteMessage(msgType, msg); err != nil {
				return
			}
		}
	})

	router.HandleFunc("/websocket", func(writer http.ResponseWriter, request *http.Request) {
		http.ServeFile(writer, request, "assets/websockets.html")
	})

	password := "secret"
	hash, _ := HashPassword(password) // ignore error for simplicity

	fmt.Println("Password: ", password)
	fmt.Println("Hash: ", hash)
	match := CheckPasswordHash(password, hash)
	fmt.Println("Match: ", match)

	http.ListenAndServe(":80", router)
}
