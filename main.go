package main

import (
	"database/sql"
	"fmt"
	"html/template"
	"log"
	"net/http"

	_ "github.com/go-sql-driver/mysql"
)

type login struct {
	hashedPassword string
	Sessiontokens  string
}

var users = map[string]login{}

func main() {
	fmt.Println("hello world")

	constring := "root:@tcp(localhost:3306)/golangproject"
	db, err := sql.Open("mysql", constring)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err = db.Ping(); err != nil {
		log.Fatal(err)
	}

	Login := func(w http.ResponseWriter, r *http.Request) {

		tmpl := template.Must(template.ParseFiles("index.html"))
		tmpl.Execute(w, nil)

		if r.Method != http.MethodPost {
			er := http.StatusMethodNotAllowed
			http.Error(w, "Invalid Method", er)
			return
		}
		email := r.FormValue("email")
		password := r.FormValue("password")

		user, ok := users[email]
		if !ok || !checkPasswordHash(password, user.hashedPassword) {
			er := http.StatusUnauthorized
			http.Error(w, "invalid username or password", er)
			return
		}
		hashedPassword, _ := hashpasswords(password)
		users[email] = login{
			hashedPassword: hashedPassword,
		}
		fmt.Println("user pulamika")
	}

	http.HandleFunc("/login", Login)

	log.Fatal(http.ListenAndServe(":8000", nil))

}
