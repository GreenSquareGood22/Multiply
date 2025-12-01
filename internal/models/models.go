package models

import (
	"time"
)

type Resume struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Content   string    `json:"content"`
	FilePath  string    `json:"file_path"`
	CreatedAt time.Time `json:"created_at"`
}

type Job struct {
	ID             string    `json:"id"`
	Title          string    `json:"title"`
	Company        string    `json:"company"`
	URL            string    `json:"url"`
	Status         string    `json:"status"`
	Location       string    `json:"location"`        // New
	Description    string    `json:"description"`     // New
	Salary         string    `json:"salary"`          // New
	ExternalID     string    `json:"external_id"`     // New
	PostedDuration string    `json:"posted_duration"` // New
	HiringStatus   string    `json:"hiring_status"`   // New
	CreatedAt      time.Time `json:"created_at"`
}

type Profile struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

type Application struct {
	ID        string    `json:"id"`
	JobID     string    `json:"job_id"`
	ResumeID  string    `json:"resume_id"`
	ProfileID string    `json:"profile_id"` // New field
	AppliedAt time.Time `json:"applied_at"`
	Outcome   string    `json:"outcome"`
	// Joined fields for convenience
	JobTitle    string `json:"job_title"`    // Joined field
	JobURL      string `json:"job_url"`      // Joined field
	ResumeName  string `json:"resume_name"`  // Joined field
	ProfileName string `json:"profile_name"` // Joined field (First + Last)
}
