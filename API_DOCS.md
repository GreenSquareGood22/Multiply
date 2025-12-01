# API Documentation

Base URL: `http://localhost:8080/api/v1`

## Jobs

### Get All Jobs
**GET** `/jobs`

Returns a list of all tracked jobs.

**Example:**
```bash
curl http://localhost:8080/api/v1/jobs
```

### Create Job
**POST** `/jobs`

Creates a new job entry.

**Request Body:**
```json
{
  "title": "Software Engineer",
  "company": "Tech Corp",
  "url": "https://example.com/job",
  "location": "Remote",
  "description": "Go developer needed",
  "salary": "$120k",
  "external_id": "12345",
  "posted_duration": "2 days ago",
  "hiring_status": "Active"
}
```

**Example:**
```bash
curl -X POST http://localhost:8080/api/v1/jobs \
  -H "Content-Type: application/json" \
  -d '{"title":"Software Engineer","company":"Tech Corp","url":"https://example.com/job"}'
```

## Resumes

### Get All Resumes
**GET** `/resumes`

Returns a list of all uploaded resumes.

**Example:**
```bash
curl http://localhost:8080/api/v1/resumes
```

### Create Resume
**POST** `/resumes`

Creates a new resume entry.

**Request Body:**
```json
{
  "name": "My Resume V1",
  "content": "Resume content here..."
}
```

**Example:**
```bash
curl -X POST http://localhost:8080/api/v1/resumes \
  -H "Content-Type: application/json" \
  -d '{"name":"My Resume V1","content":"Experienced Go Developer..."}'
```

## Applications

### Apply to Job
**POST** `/apply`

Records an application to a job using a specific resume and profile.

**Request Body:**
```json
{
  "job_id": "uuid-string",
  "resume_id": "uuid-string",
  "profile_id": "uuid-string"
}
```

**Example:**
```bash
curl -X POST http://localhost:8080/api/v1/apply \
  -H "Content-Type: application/json" \
  -d '{"job_id":"<JOB_ID>","resume_id":"<RESUME_ID>"}'
```

### Get Applications
**GET** `/applications`

Returns a list of applications. Supports filtering.

**Query Parameters:**
- `q`: Search term (job title or company)
- `status`: Filter by status (e.g., "Applied", "Interviewing")

**Example:**
```bash
curl "http://localhost:8080/api/v1/applications?status=Applied"
```

## Profiles

### Get All Profiles
**GET** `/profiles`

Returns a list of candidate profiles.

**Example:**
```bash
curl http://localhost:8080/api/v1/profiles
```

### Create Profile
**POST** `/profiles`

Creates a new candidate profile.

**Request Body:**
```json
{
  "name": "John Doe",
  "first_name": "John",
  "last_name": "Doe",
  "email": "john@example.com"
}
```

**Example:**
```bash
curl -X POST http://localhost:8080/api/v1/profiles \
  -H "Content-Type: application/json" \
  -d '{"name":"John Doe","first_name":"John","last_name":"Doe","email":"john@example.com"}'
```
