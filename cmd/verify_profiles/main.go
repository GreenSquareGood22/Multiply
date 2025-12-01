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
	// 1. Create Profile
	resp, err := http.PostForm(baseURL+"/profiles", url.Values{
		"first_name": {"Test"},
		"last_name":  {"Candidate"},
		"email":      {"test@example.com"},
	})
	if err != nil {
		panic(err)
	}
	resp.Body.Close()

	// 2. Get Profile ID
	resp, err = http.Get(baseURL + "/profiles")
	body, _ := ioutil.ReadAll(resp.Body)
	resp.Body.Close()
	// Regex to find profile ID from delete action
	profileIDRegex := regexp.MustCompile(`/profiles/([^/]+)/delete`)
	profileIDMatch := profileIDRegex.FindStringSubmatch(string(body))
	if len(profileIDMatch) < 2 {
		panic("Could not find Profile ID")
	}
	profileID := profileIDMatch[1]
	fmt.Printf("Created Profile ID: %s\n", profileID)

	// 3. Create Job
	resp, err = http.PostForm(baseURL+"/jobs", url.Values{
		"title":   {"ProfileJob"},
		"company": {"ProfileCorp"},
		"url":     {"http://profile.com"},
	})
	resp.Body.Close()

	// 4. Create Resume
	resp, err = http.PostForm(baseURL+"/resumes", url.Values{
		"name":    {"ProfileResume"},
		"content": {"ProfileContent"},
	})
	resp.Body.Close()

	// 5. Get Job and Resume IDs
	resp, err = http.Get(baseURL + "/jobs")
	body, _ = ioutil.ReadAll(resp.Body)
	resp.Body.Close()
	jobIDRegex := regexp.MustCompile(`name="job_id" value="([^"]+)"`)
	jobIDMatch := jobIDRegex.FindStringSubmatch(string(body))
	if len(jobIDMatch) < 2 {
		panic("Could not find Job ID")
	}
	jobID := jobIDMatch[1]

	resp, err = http.Get(baseURL + "/resumes")
	body, _ = ioutil.ReadAll(resp.Body)
	resp.Body.Close()
	resumeIDRegex := regexp.MustCompile(`/resumes/([^/]+)/delete`)
	resumeIDMatch := resumeIDRegex.FindStringSubmatch(string(body))
	if len(resumeIDMatch) < 2 {
		panic("Could not find Resume ID")
	}
	resumeID := resumeIDMatch[1]

	// 6. Apply with Profile
	resp, err = http.PostForm(baseURL+"/apply", url.Values{
		"job_id":     {jobID},
		"resume_id":  {resumeID},
		"profile_id": {profileID},
	})
	if err != nil {
		panic(err)
	}
	resp.Body.Close()

	// 7. Verify Dashboard
	resp, err = http.Get(baseURL + "/dashboard")
	body, _ = ioutil.ReadAll(resp.Body)
	resp.Body.Close()
	if !strings.Contains(string(body), "Test Candidate") {
		panic("Profile Name 'Test Candidate' not found in dashboard")
	}
	fmt.Println("Verification Successful: Profile Name found in dashboard.")

	// 8. Cleanup (Delete Profile)
	// This should also delete the application if cascade/logic is correct
	resp, err = http.PostForm(baseURL+"/profiles/"+profileID+"/delete", nil)
	if err != nil {
		panic(err)
	}
	resp.Body.Close()

	// Verify Application is gone (optional, but good to check)
	resp, err = http.Get(baseURL + "/dashboard")
	body, _ = ioutil.ReadAll(resp.Body)
	resp.Body.Close()
	if strings.Contains(string(body), "Test Candidate") {
		panic("Profile Name still found in dashboard after delete!")
	}
	fmt.Println("Verification Successful: Profile and Application deleted.")
}
