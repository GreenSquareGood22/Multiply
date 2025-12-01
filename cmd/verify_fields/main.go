package main

import (
	"fmt"
	"io/ioutil"
	"net/http"
	"net/url"
	"strings"
)

const baseURL = "http://localhost:8080"

func main() {
	// 1. Create Job with all fields
	resp, err := http.PostForm(baseURL+"/jobs", url.Values{
		"title":           {"FullStack Engineer"},
		"company":         {"Tech Giant"},
		"url":             {"http://techgiant.com/jobs/123"},
		"location":        {"San Francisco, CA"},
		"description":     {"Build amazing things."},
		"salary":          {"$150k - $200k"},
		"external_id":     {"JOB-12345"},
		"posted_duration": {"2 days ago"},
		"hiring_status":   {"Actively Hiring"},
	})
	if err != nil {
		panic(err)
	}
	resp.Body.Close()

	// 2. Fetch Jobs and Verify
	resp, err = http.Get(baseURL + "/jobs")
	if err != nil {
		panic(err)
	}
	body, _ := ioutil.ReadAll(resp.Body)
	resp.Body.Close()
	bodyStr := string(body)

	// Check for all fields
	fields := []string{
		"FullStack Engineer",
		"Tech Giant",
		"San Francisco, CA",
		"$150k - $200k",
		"JOB-12345",
		"2 days ago",
		"Actively Hiring",
		// Description might be in a title attribute or hidden, but let's check if it's in the HTML
		"Build amazing things.",
	}

	for _, field := range fields {
		if !strings.Contains(bodyStr, field) {
			fmt.Printf("Failed to find field: %s\n", field)
			panic("Verification Failed")
		}
	}

	fmt.Println("Verification Successful: All new fields found.")
}
