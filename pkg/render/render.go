package render

import (
	"fmt"
	"net/http"
	"html/template"
)

func renderTemplate(w http.ResponseWriter, tmpl string) {
	parsedTemplate, _ := template.ParseFiles("C:\\Users\\CODEX\\Documents\\ssser\\sss\\templates\\" + tmpl)
	err := parsedTemplate.Execute(w, nil)
	if err != nil {
		fmt.Println("error parsing template", err)
		return
	}
}