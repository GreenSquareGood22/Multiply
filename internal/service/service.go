package service

import (
	"errors"
	"job-tracker/internal/models"
	"job-tracker/internal/repository"
	"math/rand"
	"time"
)

type Service struct {
	repo *repository.Repository
}

func NewService(repo *repository.Repository) *Service {
	return &Service{repo: repo}
}

// --- Resume ---

func (s *Service) CreateResume(name, content, filePath string) error {
	return s.repo.CreateResume(&models.Resume{
		Name:     name,
		Content:  content,
		FilePath: filePath,
	})
}

func (s *Service) GetResumes() ([]models.Resume, error) {
	return s.repo.GetResumes()
}

// --- Job ---

func (s *Service) CreateJob(title, company, url, location, description, salary, externalID, postedDuration, hiringStatus string) error {
	job := &models.Job{
		Title:          title,
		Company:        company,
		URL:            url,
		Status:         "Applied", // Default status for application tracking
		Location:       location,
		Description:    description,
		Salary:         salary,
		ExternalID:     externalID,
		PostedDuration: postedDuration,
		HiringStatus:   hiringStatus,
	}
	return s.repo.CreateJob(job)
}

func (s *Service) BulkCreateJobs(jobs []models.Job) (int, error) {
	count := 0
	for _, job := range jobs {
		// Ensure default status
		if job.Status == "" {
			job.Status = "Applied"
		}
		if err := s.repo.CreateJob(&job); err != nil {
			// Continue on error? Or stop?
			// For now, let's log/ignore error and continue to try others,
			// or maybe return error. Let's return error for simplicity if one fails.
			return count, err
		}
		count++
	}
	return count, nil
}

func (s *Service) GetJobs() ([]models.Job, error) {
	return s.repo.GetJobs()
}

func (s *Service) UpdateJobStatus(id, status string) error {
	return s.repo.UpdateJobStatus(id, status)
}

// --- Application & A/B Testing ---

func (s *Service) ApplyToJob(jobID, resumeID, profileID string) error {
	// If resumeID is empty, pick a random one for A/B testing
	if resumeID == "" {
		resumes, err := s.repo.GetResumes()
		if err != nil {
			return err
		}
		if len(resumes) == 0 {
			return errors.New("no resumes available")
		}
		// Simple random selection
		rand.Seed(time.Now().UnixNano())
		resumeID = resumes[rand.Intn(len(resumes))].ID
	}

	// If profileID is empty, try to pick the first one? Or leave it empty?
	// Let's leave it empty if not provided, or maybe pick first if we want to enforce it.
	// For now, let's assume it's optional or passed from frontend.

	app := &models.Application{
		JobID:     jobID,
		ResumeID:  resumeID,
		ProfileID: profileID,
	}
	return s.repo.CreateApplication(app)
}

func (s *Service) GetApplications(search, status string) ([]models.Application, error) {
	return s.repo.GetApplications(search, status)
}

func (s *Service) UpdateApplicationOutcome(id, outcome string) error {
	return s.repo.UpdateApplicationOutcome(id, outcome)
}

func (s *Service) DeleteApplication(id string) error {
	return s.repo.DeleteApplication(id)
}

func (s *Service) DeleteJob(id string) error {
	return s.repo.DeleteJob(id)
}

func (s *Service) DeleteResume(id string) error {
	return s.repo.DeleteResume(id)
}

func (s *Service) CreateProfile(name, firstName, lastName, email string) error {
	return s.repo.CreateProfile(&models.Profile{
		Name:      name,
		FirstName: firstName,
		LastName:  lastName,
		Email:     email,
	})
}

func (s *Service) GetProfiles() ([]models.Profile, error) {
	return s.repo.GetProfiles()
}

func (s *Service) DeleteProfile(id string) error {
	return s.repo.DeleteProfile(id)
}

func (s *Service) GetDashboardStats() (map[string]interface{}, error) {
	stats, err := s.repo.GetResumeStats()
	if err != nil {
		return nil, err
	}

	funnel, err := s.repo.GetFunnelStats()
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"resume_stats": stats,
		"funnel_stats": funnel,
	}, nil
}
