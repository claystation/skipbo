package renderer

import (
	"net/http"
	"text/template"
)

type HTMLRenderer struct {
	templates *template.Template
}

func NewHTMLRenderer() *HTMLRenderer {
	return &HTMLRenderer{
		templates: template.Must(template.ParseGlob("views/*.html")),
	}
}

func (r *HTMLRenderer) Render(w http.ResponseWriter, name string) error {
	err := r.templates.ExecuteTemplate(w, name, nil)
	if err != nil {
		return err
	}
	return nil
}
