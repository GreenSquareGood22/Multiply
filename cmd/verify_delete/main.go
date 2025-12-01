package main

import (
	"fmt"
	"io/ioutil"
	"net/http"
	"net/url"
	"regexp"
	"strings"
)

const baseURL = "http://localhost:8080"

func main() {
	// 1. Create Job
	resp, err := http.PostForm(baseURL+"/jobs", url.Values{
		"title":   {"DeleteTestJob"},
		"company": {"TestCorp"},
		"url":     {"http://example.com"},
	})
	if err != nil {
		panic(err)
	}
	resp.Body.Close()

	// 2. Create Resume
	resp, err = http.PostForm(baseURL+"/resumes", url.Values{
		"name":    {"DeleteTestResume"},
		"content": {"TestContent"},
	})
	if err != nil {
		panic(err)
	}
	resp.Body.Close()

	// 3. Get IDs (naive parsing)
	// Get Job ID
	resp, err = http.Get(baseURL + "/jobs")
	if err != nil {
		panic(err)
	}
	body, _ := ioutil.ReadAll(resp.Body)
	resp.Body.Close()
	jobIDRegex := regexp.MustCompile(`name="job_id" value="([^"]+)"`)
	// Wait, the apply form is on the jobs page? No, the jobs page has an Apply button which is a form.
	// Let's look at jobs.html: <input type="hidden" name="job_id" value="{{.ID}}">
	jobIDMatch := jobIDRegex.FindStringSubmatch(string(body))
	if len(jobIDMatch) < 2 {
		fmt.Println("Could not find Job ID")
		return // Might be no jobs if DB was empty, but we just created one.
	}
	jobID := jobIDMatch[1]

	// Get Resume ID
	resp, err = http.Get(baseURL + "/resumes")
	if err != nil {
		panic(err)
	}
	body, _ = ioutil.ReadAll(resp.Body)
	resp.Body.Close()
	// Resumes page doesn't have a hidden input for ID usually?
	// Let's look at resumes.html. It lists resumes.
	// Actually, the apply form needs a resume ID.
	// The apply action is on the jobs page, but it selects a resume randomly if not provided?
	// "If resume_id is empty, pick random".
	// So we can just apply with job_id.

	// 4. Apply
	resp, err = http.PostForm(baseURL+"/apply", url.Values{
		"job_id": {jobID},
	})
	if err != nil {
		panic(err)
	}
	resp.Body.Close()

	// 5. Find Application ID to delete
	resp, err = http.Get(baseURL + "/dashboard")
	if err != nil {
		panic(err)
	}
	body, _ = ioutil.ReadAll(resp.Body)
	resp.Body.Close()

	// Look for action="/applications/{id}/delete"
	deleteRegex := regexp.MustCompile(`/applications/([^/]+)/delete`)
	deleteMatch := deleteRegex.FindStringSubmatch(string(body))
	if len(deleteMatch) < 2 {
		panic("Could not find application to delete")
	}
	appID := deleteMatch[1]
	fmt.Printf("Found App ID: %s\n", appID)

	// 6. Delete
	resp, err = http.PostForm(baseURL+"/applications/"+appID+"/delete", nil)
	if err != nil {
		panic(err)
	}
	resp.Body.Close()

	// 7. Verify Gone
	resp, err = http.Get(baseURL + "/dashboard")
	if err != nil {
		panic(err)
	}
	body, _ = ioutil.ReadAll(resp.Body)
	resp.Body.Close()

	if strings.Contains(string(body), appID) {
		panic("Application ID still present on dashboard!")
	}

	fmt.Println("Verification Successful: Application deleted.")
}
