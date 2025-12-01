package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
)

const baseURL = "http://localhost:8080/api/v1"

func main() {
	// 1. Create Job
	fmt.Println("1. Creating Job...")
	jobPayload := map[string]string{
		"title":   "API Job",
		"company": "API Corp",
		"url":     "http://api.com",
	}
	jobBody, _ := json.Marshal(jobPayload)
	resp, err := http.Post(baseURL+"/jobs", "application/json", bytes.NewBuffer(jobBody))
	if err != nil {
		panic(err)
	}
	if resp.StatusCode != http.StatusCreated {
		body, _ := ioutil.ReadAll(resp.Body)
		panic(fmt.Sprintf("Create Job failed: %s %s", resp.Status, string(body)))
	}
	resp.Body.Close()

	// 2. Create Resume
	fmt.Println("2. Creating Resume...")
	resumePayload := map[string]string{
		"name":    "API Resume",
		"content": "API Content",
	}
	resumeBody, _ := json.Marshal(resumePayload)
	resp, err = http.Post(baseURL+"/resumes", "application/json", bytes.NewBuffer(resumeBody))
	if err != nil {
		panic(err)
	}
	if resp.StatusCode != http.StatusCreated {
		body, _ := ioutil.ReadAll(resp.Body)
		panic(fmt.Sprintf("Create Resume failed: %s %s", resp.Status, string(body)))
	}
	resp.Body.Close()

	// 3. Get IDs
	fmt.Println("3. Getting IDs...")
	// Get Jobs
	resp, err = http.Get(baseURL + "/jobs")
	if err != nil {
		panic(err)
	}
	var jobs []map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&jobs)
	resp.Body.Close()

	var jobID string
	for _, j := range jobs {
		if j["title"] == "API Job" {
			jobID = j["id"].(string)
			break
		}
	}
	if jobID == "" {
		panic("Could not find API Job ID")
	}

	// Get Resumes
	resp, err = http.Get(baseURL + "/resumes")
	if err != nil {
		panic(err)
	}
	var resumes []map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&resumes)
	resp.Body.Close()

	var resumeID string
	for _, r := range resumes {
		if r["name"] == "API Resume" {
			resumeID = r["id"].(string)
			break
		}
	}
	if resumeID == "" {
		panic("Could not find API Resume ID")
	}

	// 4. Apply
	fmt.Println("4. Applying...")
	applyPayload := map[string]string{
		"job_id":    jobID,
		"resume_id": resumeID,
	}
	applyBody, _ := json.Marshal(applyPayload)
	resp, err = http.Post(baseURL+"/apply", "application/json", bytes.NewBuffer(applyBody))
	if err != nil {
		panic(err)
	}
	if resp.StatusCode != http.StatusOK {
		body, _ := ioutil.ReadAll(resp.Body)
		panic(fmt.Sprintf("Apply failed: %s %s", resp.Status, string(body)))
	}
	resp.Body.Close()

	// 5. Verify Application
	fmt.Println("5. Verifying Application...")
	resp, err = http.Get(baseURL + "/applications")
	if err != nil {
		panic(err)
	}
	var apps []map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&apps)
	resp.Body.Close()

	found := false
	for _, a := range apps {
		if a["job_id"] == jobID && a["resume_id"] == resumeID {
			found = true
			break
		}
	}
	if !found {
		panic("Application not found via API")
	}

	fmt.Println("SUCCESS: API Verification Complete!")
}
