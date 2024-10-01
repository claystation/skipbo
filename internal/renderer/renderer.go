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

func (r *HTMLRenderer) Render(w http.ResponseWriter, name string, data map[string]any) error {
	err := r.templates.ExecuteTemplate(w, name, data)
	if err != nil {
		return err
	}
	return nil
}
