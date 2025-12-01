package handlers

import (
	"encoding/csv"
	"io"
	"job-tracker/internal/models"
	"job-tracker/internal/service"
	"net/http"
	"os"
	"strings"

	"github.com/labstack/echo/v4"
)

type Handler struct {
	svc *service.Service
}

func NewHandler(svc *service.Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Home(c echo.Context) error {
	// For now, redirect to dashboard
	return c.Redirect(http.StatusSeeOther, "/dashboard")
}

func (h *Handler) Dashboard(c echo.Context) error {
	search := c.QueryParam("q")
	status := c.QueryParam("status")

	apps, err := h.svc.GetApplications(search, status)
	if err != nil {
		return c.String(http.StatusInternalServerError, err.Error())
	}

	stats, err := h.svc.GetDashboardStats()
	if err != nil {
		return c.String(http.StatusInternalServerError, err.Error())
	}

	data := map[string]interface{}{
		"Applications": apps,
		"Stats":        stats,
		"Search":       search,
		"Status":       status,
	}
	return c.Render(http.StatusOK, "dashboard.html", data)
}

func (h *Handler) Jobs(c echo.Context) error {
	jobs, err := h.svc.GetJobs()
	if err != nil {
		return c.String(http.StatusInternalServerError, err.Error())
	}
	// Also fetch profiles for the apply modal/form
	profiles, err := h.svc.GetProfiles()
	if err != nil {
		return c.String(http.StatusInternalServerError, err.Error())
	}

	return c.Render(http.StatusOK, "jobs.html", map[string]interface{}{
		"Jobs":     jobs,
		"Profiles": profiles,
		"Active":   "jobs",
	})
}

func (h *Handler) CreateJob(c echo.Context) error {
	title := c.FormValue("title")
	company := c.FormValue("company")
	url := c.FormValue("url")
	location := c.FormValue("location")
	description := c.FormValue("description")
	salary := c.FormValue("salary")
	externalID := c.FormValue("external_id")
	postedDuration := c.FormValue("posted_duration")
	hiringStatus := c.FormValue("hiring_status")

	if err := h.svc.CreateJob(title, company, url, location, description, salary, externalID, postedDuration, hiringStatus); err != nil {
		return c.String(http.StatusInternalServerError, err.Error())
	}
	return c.Redirect(http.StatusSeeOther, "/jobs")
}

func (h *Handler) UploadJobsCSV(c echo.Context) error {
	// 1. Get File
	file, err := c.FormFile("file")
	if err != nil {
		return c.String(http.StatusBadRequest, "File upload error: "+err.Error())
	}
	src, err := file.Open()
	if err != nil {
		return c.String(http.StatusInternalServerError, "File open error: "+err.Error())
	}
	defer src.Close()

	// 2. Parse CSV
	reader := csv.NewReader(src)
	records, err := reader.ReadAll()
	if err != nil {
		return c.String(http.StatusBadRequest, "CSV parse error: "+err.Error())
	}

	// 3. Convert to Jobs
	var jobs []models.Job
	for i, record := range records {
		// Skip header if present (assuming Title,Company,URL)
		if i == 0 && strings.ToLower(record[0]) == "title" {
			continue
		}
		if len(record) < 3 {
			continue // Skip invalid rows
		}
		jobs = append(jobs, models.Job{
			Title:          record[0],
			Company:        record[1],
			URL:            record[2],
			Location:       getRecord(record, 3),
			Description:    getRecord(record, 4),
			Salary:         getRecord(record, 5),
			ExternalID:     getRecord(record, 6),
			PostedDuration: getRecord(record, 7),
			HiringStatus:   getRecord(record, 8),
		})
	}

	// 4. Bulk Create
	_, err = h.svc.BulkCreateJobs(jobs)
	if err != nil {
		return c.String(http.StatusInternalServerError, "Bulk create error: "+err.Error())
	}

	return c.Redirect(http.StatusSeeOther, "/jobs")
}

func (h *Handler) Resumes(c echo.Context) error {
	resumes, err := h.svc.GetResumes()
	if err != nil {
		return c.String(http.StatusInternalServerError, err.Error())
	}
	return c.Render(http.StatusOK, "resumes.html", map[string]interface{}{
		"Resumes": resumes,
		"Active":  "resumes",
	})
}

// ... (skipping CreateResume and others)

func (h *Handler) GetProfiles(c echo.Context) error {
	profiles, err := h.svc.GetProfiles()
	if err != nil {
		return c.String(http.StatusInternalServerError, err.Error())
	}
	return c.Render(http.StatusOK, "profiles.html", map[string]interface{}{
		"Profiles": profiles,
		"Active":   "profiles",
	})
}

func (h *Handler) CreateResume(c echo.Context) error {
	name := c.FormValue("name")
	content := c.FormValue("content")

	// Handle File Upload
	var filePath string
	file, err := c.FormFile("file")
	if err == nil {
		// Source
		src, err := file.Open()
		if err != nil {
			return err
		}
		defer src.Close()

		// Destination
		dstPath := "web/uploads/" + file.Filename
		dst, err := os.Create(dstPath)
		if err != nil {
			return err
		}
		defer dst.Close()

		// Copy
		if _, err = io.Copy(dst, src); err != nil {
			return err
		}
		filePath = "/static/uploads/" + file.Filename
	}

	if err := h.svc.CreateResume(name, content, filePath); err != nil {
		return c.String(http.StatusInternalServerError, err.Error())
	}
	return c.Redirect(http.StatusSeeOther, "/resumes")
}

func (h *Handler) UpdateOutcome(c echo.Context) error {
	id := c.Param("id")
	outcome := c.FormValue("outcome")

	if err := h.svc.UpdateApplicationOutcome(id, outcome); err != nil {
		return c.String(http.StatusInternalServerError, err.Error())
	}
	return c.Redirect(http.StatusSeeOther, "/dashboard")
}

func (h *Handler) DeleteApplication(c echo.Context) error {
	id := c.Param("id")
	if err := h.svc.DeleteApplication(id); err != nil {
		return c.String(http.StatusInternalServerError, err.Error())
	}
	return c.Redirect(http.StatusSeeOther, "/dashboard")
}

func (h *Handler) DeleteJob(c echo.Context) error {
	id := c.Param("id")
	if err := h.svc.DeleteJob(id); err != nil {
		return c.String(http.StatusInternalServerError, err.Error())
	}
	return c.Redirect(http.StatusSeeOther, "/jobs")
}

func (h *Handler) DeleteResume(c echo.Context) error {
	id := c.Param("id")
	if err := h.svc.DeleteResume(id); err != nil {
		return c.String(http.StatusInternalServerError, err.Error())
	}
	return c.Redirect(http.StatusSeeOther, "/resumes")
}

func (h *Handler) CreateProfile(c echo.Context) error {
	name := c.FormValue("name")
	firstName := c.FormValue("first_name")
	lastName := c.FormValue("last_name")
	email := c.FormValue("email")

	if err := h.svc.CreateProfile(name, firstName, lastName, email); err != nil {
		return c.String(http.StatusInternalServerError, err.Error())
	}
	return c.Redirect(http.StatusSeeOther, "/profiles")
}

func (h *Handler) DeleteProfile(c echo.Context) error {
	id := c.Param("id")
	if err := h.svc.DeleteProfile(id); err != nil {
		return c.String(http.StatusInternalServerError, err.Error())
	}
	return c.Redirect(http.StatusSeeOther, "/profiles")
}

func (h *Handler) Apply(c echo.Context) error {
	jobID := c.FormValue("job_id")
	resumeID := c.FormValue("resume_id")
	profileID := c.FormValue("profile_id")

	if err := h.svc.ApplyToJob(jobID, resumeID, profileID); err != nil {
		return c.String(http.StatusInternalServerError, err.Error())
	}
	return c.Redirect(http.StatusSeeOther, "/dashboard")
}

func getRecord(record []string, index int) string {
	if index < len(record) {
		return record[index]
	}
	return ""
}
