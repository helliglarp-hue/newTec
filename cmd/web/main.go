package main

import (
	
	"fmt"
	"net/http"
)

const portNumber = ":8080"

func main() {
	http.HandleFunc("/", Home)
	http.HandleFunc("/about", About)

	fmt.Println(fmt.Sprintf("Starting app on port %s", portNumber))
	_ = http.ListenAndServe(portNumber, nil)

}

// package main

// import (
// 	"log"
// 	"net/http"
// 	"text/template"
// )

// const portNumber = ":8080"

// var templates = map[string]*template.Template{
// 	"home":  nil,
// 	"about": nil,
// }

// func init() {
// 	var err error
// 	templates["home"], err = template.ParseFiles("../templates/home.page.tmpl")
// 	if err != nil {
// 		log.Fatalf("Failed to parse home template: %v", err)
// 	}
// 	templates["about"], err = template.ParseFiles("../templates/about.page.tmpl")
// 	if err != nil {
// 		log.Fatalf("Failed to parse about template: %v", err)
// 	}
// }

// func renderTemplate(w http.ResponseWriter, tmpl string) {
// 	t, exists := templates[tmpl]
// 	if !exists {
// 		log.Printf("Template %s not found", tmpl)
// 		http.Error(w, "Internal server error", http.StatusInternalServerError)
// 		return
// 	}
// 	err := t.Execute(w, nil)
// 	if err != nil {
// 		log.Printf("Error executing template %s: %v", tmpl, err)
// 		http.Error(w, "Internal server error", http.StatusInternalServerError)
// 	}
// }

// func Home(w http.ResponseWriter, r *http.Request) {
// 	defer func() {
// 		if rec := recover(); rec != nil {
// 			log.Printf("Panic recovered in Home: %v", rec)
// 			http.Error(w, "Internal server error", http.StatusInternalServerError)
// 		}
// 	}()
// 	log.Println("Handling request to /")
// 	renderTemplate(w, "home")
// }

// func About(w http.ResponseWriter, r *http.Request) {
// 	defer func() {
// 		if rec := recover(); rec != nil {
// 			log.Printf("Panic recovered in About: %v", rec)
// 			http.Error(w, "Internal server error", http.StatusInternalServerError)
// 		}
// 	}()
// 	log.Println("Handling request to /about")
// 	renderTemplate(w, "about")
// }

// func main() {
// 	http.HandleFunc("/", Home)
// 	http.HandleFunc("/about", About)

// 	log.Printf("Starting server on http://localhost%s", portNumber)
// 	if err := http.ListenAndServe(portNumber, nil); err != nil {
// 		log.Fatalf("Server failed to start: %v", err)
// 	}
// }
