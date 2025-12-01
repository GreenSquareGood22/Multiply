CREATE TABLE IF NOT EXISTS resumes (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    content TEXT, -- Made optional
    file_path TEXT, -- New column
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS jobs (
    id TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    company TEXT NOT NULL,
    url TEXT NOT NULL,
    status TEXT NOT NULL,
    location TEXT, -- New column
    description TEXT, -- New column
    salary TEXT, -- New column
    external_id TEXT, -- New column (job_id)
    posted_duration TEXT, -- New column (posted)
    hiring_status TEXT, -- New column (status from user request)
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS profiles (
    id TEXT PRIMARY KEY,
    name TEXT,
    first_name TEXT NOT NULL,
    last_name TEXT NOT NULL,
    email TEXT NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS applications (
    id TEXT PRIMARY KEY,
    job_id TEXT NOT NULL,
    resume_id TEXT NOT NULL,
    profile_id TEXT, -- New column, nullable for backward compatibility or optional
    applied_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    outcome TEXT DEFAULT 'No Response',
    FOREIGN KEY (job_id) REFERENCES jobs(id),
    FOREIGN KEY (resume_id) REFERENCES resumes(id),
    FOREIGN KEY (profile_id) REFERENCES profiles(id)
);
