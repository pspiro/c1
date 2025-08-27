package main

import (
	"abc/database"
	"abc/handlers"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	// "strconv"
	// "strings"

	_ "github.com/lib/pq"
)

// type Handler = func(w http.ResponseWriter, r *http.Request)
type MyHandler = func(w http.ResponseWriter, r *http.Request, param string)

/* todo: use the anti-sql injection techniques:
(is this necessary with api?)
headers
sanitize, filter, validate inputs
escape outputs
*/

func main() {
	log.SetOutput(os.Stdout)

	database.Init()
	defer database.Db.Close()

	// http.HandleFunc("/create-account", handler1)
	// http.HandleFunc("/read-account/", handler2)

	handle("/create-account", handlers.CreateAccount)
	handle("/read-account/", handlers.ReadAccount)
	handle("/update-account/", handlers.UpdateAccount)
	handle("/delete-account/", handlers.DeleteAccount)
	handle("/search-account", handlers.SearchAccount)
	handle("/", handlers.EndpointNotFound)

	fmt.Println("Server running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func handle(endpoint string, handler MyHandler) {
	http.HandleFunc(endpoint, func(w http.ResponseWriter, r *http.Request) {
		// catch panic which occurs if there is an error
		defer func() {
			if ex := recover(); ex != nil {
				handlers.HandleError(w, ex) // ex could be string or error
			}
		}()

		// extract the parameter, e.g. /read-account/{account_id}
		param := strings.TrimPrefix(r.URL.Path, endpoint)

		// handle the request
		handler(w, r, param)
	})
}
