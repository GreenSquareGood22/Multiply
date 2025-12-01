package main

import (
	"bytes"
	"encoding/json"
	"html/template"
	"io"
	"job-tracker/internal/api"
	"job-tracker/internal/handlers"
	"job-tracker/internal/repository"
	"job-tracker/internal/service"
	"log"
	"net/http"
	"sync"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

// HTMLRenderer implements echo.Renderer using a sync.Pool for memory safety.
type HTMLRenderer struct {
	pool      *sync.Pool
	templates map[string]*template.Template
}

// NewHTMLRenderer creates a new renderer with the given template registry.
func NewHTMLRenderer(templates map[string]*template.Template) *HTMLRenderer {
	return &HTMLRenderer{
		templates: templates,
		pool: &sync.Pool{
			New: func() interface{} {
				// Pre-allocate 1KB to reduce initial re-sizing
				return bytes.NewBuffer(make([]byte, 0, 1024))
			},
		},
	}
}

// Render implements the echo.Renderer interface.
// It renders the template into a buffer first to ensure validity before
// writing anything to the actual HTTP response stream.
func (r *HTMLRenderer) Render(w io.Writer, name string, data interface{}, c echo.Context) error {
	// 1. Acquire a buffer from the pool
	b := r.pool.Get().(*bytes.Buffer)
	b.Reset()
	defer r.pool.Put(b)

	// 2. Look up the template
	tmpl, ok := r.templates[name]
	if !ok {
		return echo.NewHTTPError(http.StatusInternalServerError, "Template not found: "+name)
	}

	// 3. Render into the BUFFER (Safe Step)
	// We write to 'b' (memory), not 'w' (network).
	// Note: We use "layout.html" based on your previous snippet's logic.
	err := tmpl.ExecuteTemplate(b, "layout.html", data)
	if err != nil {
		// If rendering fails, we return the error immediately.
		// Since we haven't written to 'w' yet, Echo can still intercept this
		// and send a clean 500 JSON or Error Page to the user.
		return echo.NewHTTPError(http.StatusInternalServerError, "Template rendering failed: "+err.Error())
	}

	// 4. Flush to the response
	// We only reach this step if the HTML was generated successfully.
	_, err = b.WriteTo(w)
	return err
}

/*
type TemplateRegistry struct {
	templates map[string]*template.Template
}

func (t *TemplateRegistry) Render(w io.Writer, name string, data interface{}, c echo.Context) error {
	tmpl, ok := t.templates[name]
	if !ok {
		return echo.NewHTTPError(http.StatusInternalServerError, "Template not found: "+name)
	}
	return tmpl.ExecuteTemplate(w, "layout.html", data)
}
*/

func main() {
	// Initialize DB
	db, err := repository.NewDB("tracker.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Initialize Schema
	if err := repository.InitializeSchema(db, "schema.sql"); err != nil {
		log.Fatal(err)
	}

	// Initialize Layers
	repo := repository.NewRepository(db)
	svc := service.NewService(repo)
	h := handlers.NewHandler(svc)
	apiHandler := api.NewHandler(svc)

	// Initialize Echo
	e := echo.New()
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	// Setup Templates
	templates := make(map[string]*template.Template)
	pages := []string{"dashboard.html", "jobs.html", "resumes.html", "profiles.html"}

	funcMap := template.FuncMap{
		"json": func(v interface{}) template.JS {
			a, _ := json.Marshal(v)
			return template.JS(a)
		},
	}

	for _, page := range pages {
		templates[page] = template.Must(template.New(page).Funcs(funcMap).ParseFiles("web/templates/layout.html", "web/templates/"+page))
	}
	e.Renderer = NewHTMLRenderer(templates)

	// Static Files
	e.Static("/static", "web/static")
	e.Static("/static/uploads", "web/uploads")

	// Routes (HTML)
	e.GET("/", h.Home)
	e.GET("/dashboard", h.Dashboard)

	e.GET("/jobs", h.Jobs)
	e.POST("/jobs", h.CreateJob)
	e.POST("/jobs/upload", h.UploadJobsCSV)
	e.POST("/jobs/:id/delete", h.DeleteJob)

	e.GET("/resumes", h.Resumes)
	e.POST("/resumes", h.CreateResume)

	e.POST("/apply", h.Apply)
	e.POST("/applications/:id/outcome", h.UpdateOutcome)
	e.POST("/applications/:id/delete", h.DeleteApplication)
	e.POST("/resumes/:id/delete", h.DeleteResume)

	e.GET("/profiles", h.GetProfiles)
	e.POST("/profiles", h.CreateProfile)
	e.POST("/profiles/:id/delete", h.DeleteProfile)

	// Routes (API)
	v1 := e.Group("/api/v1")
	v1.GET("/jobs", apiHandler.GetJobs)
	v1.POST("/jobs", apiHandler.CreateJob)
	v1.GET("/resumes", apiHandler.GetResumes)
	v1.POST("/resumes", apiHandler.CreateResume)
	v1.POST("/apply", apiHandler.Apply)
	v1.GET("/applications", apiHandler.GetApplications)
	v1.GET("/profiles", apiHandler.GetProfiles)
	v1.POST("/profiles", apiHandler.CreateProfile)

	// Start Server
	e.Logger.Fatal(e.Start(":8080"))
}
