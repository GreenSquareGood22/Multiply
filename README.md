# Job Application Tracker & A/B Tester

A Go-based application to track job applications and A/B test resumes.

## Features

- **Dashboard**: View application statistics and recent activity.
- **Jobs**: Manage job listings and track their status.
- **Resumes**: Upload and manage multiple versions of your resume.
- **A/B Testing**: Automatically or manually select resumes for applications and track their success rates.

## Tech Stack

- **Backend**: Go (Echo Framework)
- **Database**: SQLite
- **Frontend**: HTML, HTMX, Tailwind CSS

## Getting Started

1.  **Install Dependencies**:
    ```bash
    go mod tidy
    ```

2.  **Run the Server**:
    ```bash
    go run cmd/server/main.go
    ```

3.  **Access the App**:
    Open [http://localhost:8080](http://localhost:8080) in your browser.

## Project Structure

- `cmd/server`: Main entry point.
- `internal/models`: Data models.
- `internal/repository`: Database access.
- `internal/service`: Business logic.
- `internal/handlers`: HTTP handlers.
- `web/templates`: HTML templates.
- `web/static`: Static assets.
