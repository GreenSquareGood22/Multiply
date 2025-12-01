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
		"title":   {"BugfixJob"},
		"company": {"BugfixCorp"},
		"url":     {"http://bugfix.com"},
	})
	if err != nil {
		panic(err)
	}
	resp.Body.Close()

	// 2. Create Resume
	resp, err = http.PostForm(baseURL+"/resumes", url.Values{
		"name":    {"BugfixResume"},
		"content": {"BugfixContent"},
	})
	if err != nil {
		panic(err)
	}
	resp.Body.Close()

	// 3. Get IDs
	resp, err = http.Get(baseURL + "/jobs")
	body, _ := ioutil.ReadAll(resp.Body)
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

	// 4. Apply
	resp, err = http.PostForm(baseURL+"/apply", url.Values{
		"job_id": {jobID},
		// We need to force this resume ID, but the apply handler takes it from form if present,
		// or random if not. The form on jobs page doesn't send resume_id.
		// But the handler supports it: resumeID := c.FormValue("resume_id")
		"resume_id": {resumeID},
	})
	if err != nil {
		panic(err)
	}
	resp.Body.Close()

	// 5. Check Stats (Should show up)
	// We can't easily parse JSON from dashboard HTML, but we can check if resume ID is present in the stats section.
	resp, err = http.Get(baseURL + "/dashboard")
	body, _ = ioutil.ReadAll(resp.Body)
	resp.Body.Close()
	if !strings.Contains(string(body), resumeID) {
		panic("Resume ID not found in dashboard stats before delete")
	}

	// 6. Delete Resume
	fmt.Printf("Deleting Resume ID: %s\n", resumeID)
	resp, err = http.PostForm(baseURL+"/resumes/"+resumeID+"/delete", nil)
	if err != nil {
		panic(err)
	}
	resp.Body.Close()

	// 7. Check Stats (Should NOT show up)
	resp, err = http.Get(baseURL + "/dashboard")
	body, _ = ioutil.ReadAll(resp.Body)
	resp.Body.Close()
	if strings.Contains(string(body), "Resume ID: "+resumeID) {
		panic("Resume ID STILL found in dashboard stats after delete!")
	}

	fmt.Println("Verification Successful: Deleted resume stats are gone.")
}
