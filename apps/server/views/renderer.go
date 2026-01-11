package views

import (
	"fflames-server/config"
	"fflames-server/logger"
	"html/template"
	"net/http"
	"path/filepath"
)

var templates *template.Template

// InitTemplates parses all templates from the templates directory
func InitTemplates() error {
	templatesDir := config.AppConfig.TemplatesDir

	// Parse all HTML files in the templates directory
	pattern := filepath.Join(templatesDir, "**/*.html")
	tmpl, err := template.ParseGlob(pattern)
	if err != nil {
		// Try alternative pattern for nested directories
		tmpl = template.New("")

		// Parse layout
		layoutPath := filepath.Join(templatesDir, "layout.html")
		if _, err := tmpl.ParseFiles(layoutPath); err != nil {
			return err
		}

		// Parse pages
		pagesPattern := filepath.Join(templatesDir, "pages/*.html")
		if _, err := tmpl.ParseGlob(pagesPattern); err != nil {
			return err
		}

		// Parse partials
		partialsPattern := filepath.Join(templatesDir, "partials/*.html")
		if _, err := tmpl.ParseGlob(partialsPattern); err != nil {
			return err
		}
	}

	templates = tmpl
	logger.Info("Templates loaded successfully")
	return nil
}

// RenderTemplate renders a template with the given data
func RenderTemplate(w http.ResponseWriter, name string, data interface{}) {
	if templates == nil {
		http.Error(w, "Templates not initialized", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	if err := templates.ExecuteTemplate(w, name, data); err != nil {
		logger.Error("Error rendering template", "template", name, "error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}
