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
	// 1. Create Job to Delete
	resp, err := http.PostForm(baseURL+"/jobs", url.Values{
		"title":   {"DeleteMeJob"},
		"company": {"DeleteCorp"},
		"url":     {"http://delete.me"},
	})
	if err != nil {
		panic(err)
	}
	resp.Body.Close()

	// 2. Create Resume to Delete
	resp, err = http.PostForm(baseURL+"/resumes", url.Values{
		"name":    {"DeleteMeResume"},
		"content": {"DeleteContent"},
	})
	if err != nil {
		panic(err)
	}
	resp.Body.Close()

	// 3. Verify they exist
	resp, err = http.Get(baseURL + "/jobs")
	if err != nil {
		panic(err)
	}
	body, _ := ioutil.ReadAll(resp.Body)
	resp.Body.Close()
	if !strings.Contains(string(body), "DeleteMeJob") {
		panic("Job not created")
	}

	// Extract Job ID
	jobIDRegex := regexp.MustCompile(`name="job_id" value="([^"]+)"`)
	jobIDMatch := jobIDRegex.FindStringSubmatch(string(body))
	if len(jobIDMatch) < 2 {
		panic("Could not find Job ID")
	}
	jobID := jobIDMatch[1]

	resp, err = http.Get(baseURL + "/resumes")
	if err != nil {
		panic(err)
	}
	body, _ = ioutil.ReadAll(resp.Body)
	resp.Body.Close()
	if !strings.Contains(string(body), "DeleteMeResume") {
		panic("Resume not created")
	}

	// Extract Resume ID - Resumes page doesn't have hidden input easily accessible?
	// Actually, the delete form I just added has it!
	// <form action="/resumes/{{.ID}}/delete" ...
	resumeIDRegex := regexp.MustCompile(`/resumes/([^/]+)/delete`)
	resumeIDMatch := resumeIDRegex.FindStringSubmatch(string(body))
	if len(resumeIDMatch) < 2 {
		panic("Could not find Resume ID")
	}
	resumeID := resumeIDMatch[1]

	// 4. Delete Job
	fmt.Printf("Deleting Job ID: %s\n", jobID)
	resp, err = http.PostForm(baseURL+"/jobs/"+jobID+"/delete", nil)
	if err != nil {
		panic(err)
	}
	resp.Body.Close()

	// 5. Delete Resume
	fmt.Printf("Deleting Resume ID: %s\n", resumeID)
	resp, err = http.PostForm(baseURL+"/resumes/"+resumeID+"/delete", nil)
	if err != nil {
		panic(err)
	}
	resp.Body.Close()

	// 6. Verify Gone
	resp, err = http.Get(baseURL + "/jobs")
	if err != nil {
		panic(err)
	}
	body, _ = ioutil.ReadAll(resp.Body)
	resp.Body.Close()
	if strings.Contains(string(body), "DeleteMeJob") {
		panic("Job still exists!")
	}

	resp, err = http.Get(baseURL + "/resumes")
	if err != nil {
		panic(err)
	}
	body, _ = ioutil.ReadAll(resp.Body)
	resp.Body.Close()
	if strings.Contains(string(body), "DeleteMeResume") {
		panic("Resume still exists!")
	}

	fmt.Println("Verification Successful: Job and Resume deleted.")
}
