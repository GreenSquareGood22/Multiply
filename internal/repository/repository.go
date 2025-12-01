package repository

import (
	"database/sql"
	"job-tracker/internal/models"
	"time"

	"github.com/google/uuid"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// --- Resume Operations ---

func (r *Repository) CreateResume(resume *models.Resume) error {
	resume.ID = uuid.New().String()
	resume.CreatedAt = time.Now()
	_, err := r.db.Exec("INSERT INTO resumes (id, name, content, file_path, created_at) VALUES (?, ?, ?, ?, ?)",
		resume.ID, resume.Name, resume.Content, resume.FilePath, resume.CreatedAt)
	return err
}

func (r *Repository) GetResumes() ([]models.Resume, error) {
	rows, err := r.db.Query("SELECT id, name, content, file_path, created_at FROM resumes ORDER BY created_at DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var resumes []models.Resume
	for rows.Next() {
		var res models.Resume
		var content, filePath sql.NullString
		if err := rows.Scan(&res.ID, &res.Name, &content, &filePath, &res.CreatedAt); err != nil {
			return nil, err
		}
		res.Content = content.String
		res.FilePath = filePath.String
		resumes = append(resumes, res)
	}
	return resumes, nil
}

func (r *Repository) GetResume(id string) (*models.Resume, error) {
	var res models.Resume
	var content, filePath sql.NullString
	err := r.db.QueryRow("SELECT id, name, content, file_path, created_at FROM resumes WHERE id = ?", id).
		Scan(&res.ID, &res.Name, &content, &filePath, &res.CreatedAt)
	if err != nil {
		return nil, err
	}
	res.Content = content.String
	res.FilePath = filePath.String
	return &res, nil
}

// --- Job Operations ---

func (r *Repository) CreateJob(job *models.Job) error {
	job.ID = uuid.New().String()
	job.CreatedAt = time.Now()
	_, err := r.db.Exec("INSERT INTO jobs (id, title, company, url, status, location, description, salary, external_id, posted_duration, hiring_status, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
		job.ID, job.Title, job.Company, job.URL, job.Status, job.Location, job.Description, job.Salary, job.ExternalID, job.PostedDuration, job.HiringStatus, job.CreatedAt)
	return err
}

func (r *Repository) GetJobs() ([]models.Job, error) {
	rows, err := r.db.Query("SELECT id, title, company, url, status, location, description, salary, external_id, posted_duration, hiring_status, created_at FROM jobs ORDER BY created_at DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var jobs []models.Job
	for rows.Next() {
		var job models.Job
		var location, description, salary, externalID, postedDuration, hiringStatus sql.NullString
		if err := rows.Scan(&job.ID, &job.Title, &job.Company, &job.URL, &job.Status, &location, &description, &salary, &externalID, &postedDuration, &hiringStatus, &job.CreatedAt); err != nil {
			return nil, err
		}
		job.Location = location.String
		job.Description = description.String
		job.Salary = salary.String
		job.ExternalID = externalID.String
		job.PostedDuration = postedDuration.String
		job.HiringStatus = hiringStatus.String
		jobs = append(jobs, job)
	}
	return jobs, nil
}

func (r *Repository) UpdateJobStatus(id, status string) error {
	_, err := r.db.Exec("UPDATE jobs SET status = ? WHERE id = ?", status, id)
	return err
}

// --- Application Operations ---

func (r *Repository) CreateApplication(app *models.Application) error {
	app.ID = uuid.New().String()
	app.AppliedAt = time.Now()
	if app.Outcome == "" {
		app.Outcome = "No Response"
	}
	_, err := r.db.Exec("INSERT INTO applications (id, job_id, resume_id, profile_id, applied_at, outcome) VALUES (?, ?, ?, ?, ?, ?)",
		app.ID, app.JobID, app.ResumeID, sql.NullString{String: app.ProfileID, Valid: app.ProfileID != ""}, app.AppliedAt, app.Outcome)
	return err
}

func (r *Repository) GetApplications(search, status string) ([]models.Application, error) {
	query := `
		SELECT a.id, a.job_id, a.resume_id, a.profile_id, a.applied_at, a.outcome, j.title, j.url, r.name, p.first_name, p.last_name, j.company
		FROM applications a
		JOIN jobs j ON a.job_id = j.id
		JOIN resumes r ON a.resume_id = r.id
		LEFT JOIN profiles p ON a.profile_id = p.id
		WHERE 1=1
	`
	var args []interface{}

	if search != "" {
		query += " AND (j.title LIKE ? OR j.company LIKE ?)"
		searchTerm := "%" + search + "%"
		args = append(args, searchTerm, searchTerm)
	}

	if status != "" {
		query += " AND a.outcome = ?"
		args = append(args, status)
	}

	query += " ORDER BY a.applied_at DESC"

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var apps []models.Application
	for rows.Next() {
		var app models.Application
		var profileID, firstName, lastName, company sql.NullString
		if err := rows.Scan(&app.ID, &app.JobID, &app.ResumeID, &profileID, &app.AppliedAt, &app.Outcome, &app.JobTitle, &app.JobURL, &app.ResumeName, &firstName, &lastName, &company); err != nil {
			return nil, err
		}
		app.ProfileID = profileID.String
		if firstName.Valid && lastName.Valid {
			app.ProfileName = firstName.String + " " + lastName.String
		} else {
			app.ProfileName = "N/A"
		}
		// We don't strictly need company in the Application struct for the list unless we want to show it,
		// but I added it to the query to support the search.
		// Let's assume we might want to show it later or just ignore it here.
		// Wait, I need to scan it if I select it.
		// I'll just ignore it for now in the struct if it's not there, but I need to scan it.
		// Actually, let's check if Application struct has Company. It doesn't.
		// I'll just scan it into a local var.

		apps = append(apps, app)
	}
	return apps, nil
}

func (r *Repository) UpdateApplicationOutcome(id, outcome string) error {
	_, err := r.db.Exec("UPDATE applications SET outcome = ? WHERE id = ?", outcome, id)
	return err
}

func (r *Repository) DeleteApplication(id string) error {
	_, err := r.db.Exec("DELETE FROM applications WHERE id = ?", id)
	return err
}

func (r *Repository) DeleteJob(id string) error {
	// Delete applications for this job first
	if _, err := r.db.Exec("DELETE FROM applications WHERE job_id = ?", id); err != nil {
		return err
	}
	_, err := r.db.Exec("DELETE FROM jobs WHERE id = ?", id)
	return err
}

func (r *Repository) DeleteResume(id string) error {
	// Delete applications for this resume first
	if _, err := r.db.Exec("DELETE FROM applications WHERE resume_id = ?", id); err != nil {
		return err
	}
	_, err := r.db.Exec("DELETE FROM resumes WHERE id = ?", id)
	return err
}

// --- Profile Operations ---

func (r *Repository) CreateProfile(profile *models.Profile) error {
	profile.ID = uuid.New().String()
	profile.CreatedAt = time.Now()
	_, err := r.db.Exec("INSERT INTO profiles (id, name, first_name, last_name, email, created_at) VALUES (?, ?, ?, ?, ?, ?)",
		profile.ID, profile.Name, profile.FirstName, profile.LastName, profile.Email, profile.CreatedAt)
	return err
}

func (r *Repository) GetProfiles() ([]models.Profile, error) {
	rows, err := r.db.Query("SELECT id, name, first_name, last_name, email, created_at FROM profiles ORDER BY created_at DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var profiles []models.Profile
	for rows.Next() {
		var p models.Profile
		var name sql.NullString
		if err := rows.Scan(&p.ID, &name, &p.FirstName, &p.LastName, &p.Email, &p.CreatedAt); err != nil {
			return nil, err
		}
		p.Name = name.String
		profiles = append(profiles, p)
	}
	return profiles, nil
}

func (r *Repository) DeleteProfile(id string) error {
	// Delete applications for this profile first
	if _, err := r.db.Exec("DELETE FROM applications WHERE profile_id = ?", id); err != nil {
		return err
	}
	_, err := r.db.Exec("DELETE FROM profiles WHERE id = ?", id)
	return err
}

func (r *Repository) GetResumeStats() (map[string]map[string]int, error) {
	// Returns a map of ResumeID -> Outcome -> Count
	// Join with resumes table to ensure we only get stats for existing resumes
	query := `
		SELECT a.resume_id, a.outcome, COUNT(*) 
		FROM applications a
		JOIN resumes r ON a.resume_id = r.id
		GROUP BY a.resume_id, a.outcome
	`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	stats := make(map[string]map[string]int)
	for rows.Next() {
		var resumeID, outcome string
		var count int
		if err := rows.Scan(&resumeID, &outcome, &count); err != nil {
			return nil, err
		}
		if _, ok := stats[resumeID]; !ok {
			stats[resumeID] = make(map[string]int)
		}
		stats[resumeID][outcome] = count
	}
	return stats, nil
}

func (r *Repository) GetFunnelStats() (map[string]int, error) {
	rows, err := r.db.Query("SELECT outcome, COUNT(*) FROM applications GROUP BY outcome")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	stats := map[string]int{
		"Applied":   0,
		"Interview": 0,
		"Offer":     0,
		"Rejected":  0,
	}

	for rows.Next() {
		var outcome string
		var count int
		if err := rows.Scan(&outcome, &count); err != nil {
			return nil, err
		}
		stats[outcome] = count
	}

	// Calculate Total
	total := 0
	for _, count := range stats {
		total += count
	}
	stats["Total"] = total

	return stats, nil
}
