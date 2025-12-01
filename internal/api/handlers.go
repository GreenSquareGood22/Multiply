package api

import (
	"job-tracker/internal/models"
	"job-tracker/internal/service"
	"net/http"

	"github.com/labstack/echo/v4"
)

type Handler struct {
	svc *service.Service
}

func NewHandler(svc *service.Service) *Handler {
	return &Handler{svc: svc}
}

// --- Jobs ---

func (h *Handler) GetJobs(c echo.Context) error {
	jobs, err := h.svc.GetJobs()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, jobs)
}

func (h *Handler) CreateJob(c echo.Context) error {
	var job models.Job
	if err := c.Bind(&job); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	if err := h.svc.CreateJob(job.Title, job.Company, job.URL, job.Location, job.Description, job.Salary, job.ExternalID, job.PostedDuration, job.HiringStatus); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusCreated, map[string]string{"message": "Job created successfully"})
}

// --- Resumes ---

func (h *Handler) GetResumes(c echo.Context) error {
	resumes, err := h.svc.GetResumes()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, resumes)
}

func (h *Handler) CreateResume(c echo.Context) error {
	// Note: File upload via JSON is tricky. Usually done via multipart/form-data.
	// For this API, we might accept base64 content or just metadata if we want pure JSON.
	// However, to keep it simple and consistent with the "JSON API" request, let's assume
	// we might receive content as a string or we might need to handle multipart here too but return JSON.
	// But the user asked for a JSON API.
	// Let's support a simple JSON payload where content is just text for now, or maybe base64.
	// Given the existing service takes a filePath, we might need to handle file writing here.
	// For simplicity in this iteration, let's assume the "content" field is the text content of the resume.
	// If file upload is strictly required, we'd need multipart.
	// Let's stick to JSON binding for metadata/text content.

	type CreateResumeRequest struct {
		Name    string `json:"name"`
		Content string `json:"content"`
	}

	var req CreateResumeRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	// We don't have a file path from JSON. We can pass empty string or create a dummy file.
	// Service expects filePath. Let's pass empty for now as it might be optional for text-only resumes?
	// Looking at service:
	// func (s *Service) CreateResume(name, content, filePath string) error
	// It just stores it.

	if err := h.svc.CreateResume(req.Name, req.Content, ""); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusCreated, map[string]string{"message": "Resume created successfully"})
}

// --- Applications ---

func (h *Handler) Apply(c echo.Context) error {
	type ApplyRequest struct {
		JobID     string `json:"job_id"`
		ResumeID  string `json:"resume_id"`
		ProfileID string `json:"profile_id"`
	}

	var req ApplyRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	if err := h.svc.ApplyToJob(req.JobID, req.ResumeID, req.ProfileID); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]string{"message": "Applied successfully"})
}

func (h *Handler) GetApplications(c echo.Context) error {
	search := c.QueryParam("q")
	status := c.QueryParam("status")

	apps, err := h.svc.GetApplications(search, status)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, apps)
}

// --- Profiles ---

func (h *Handler) GetProfiles(c echo.Context) error {
	profiles, err := h.svc.GetProfiles()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, profiles)
}

func (h *Handler) CreateProfile(c echo.Context) error {
	var profile models.Profile
	if err := c.Bind(&profile); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	if err := h.svc.CreateProfile(profile.Name, profile.FirstName, profile.LastName, profile.Email); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusCreated, map[string]string{"message": "Profile created successfully"})
}
