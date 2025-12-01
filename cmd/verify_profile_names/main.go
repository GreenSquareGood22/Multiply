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
	// 0. Create a Job (needed for the apply form to appear)
	http.PostForm(baseURL+"/jobs", url.Values{
		"title":   {"Software Engineer"},
		"company": {"Tech Corp"},
		"url":     {"http://example.com"},
	})

	// 1. Create Profile with Name
	resp, err := http.PostForm(baseURL+"/profiles", url.Values{
		"name":       {"TestPersona"},
		"first_name": {"John"},
		"last_name":  {"Doe"},
		"email":      {"john@test.com"},
	})
	if err != nil {
		panic(err)
	}
	resp.Body.Close()

	// 2. Verify Profile List shows Name
	resp, err = http.Get(baseURL + "/profiles")
	body, _ := ioutil.ReadAll(resp.Body)
	resp.Body.Close()
	if !strings.Contains(string(body), "TestPersona") {
		panic("Profile Name 'TestPersona' not found in list")
	}

	// 3. Verify Jobs Apply Modal shows Name
	resp, err = http.Get(baseURL + "/jobs")
	body, _ = ioutil.ReadAll(resp.Body)
	resp.Body.Close()
	bodyStr := string(body)
	// Normalize whitespace
	bodyStr = strings.ReplaceAll(bodyStr, "\n", " ")
	bodyStr = strings.ReplaceAll(bodyStr, "\t", " ")
	for strings.Contains(bodyStr, "  ") {
		bodyStr = strings.ReplaceAll(bodyStr, "  ", " ")
	}

	if !strings.Contains(bodyStr, "TestPersona (John Doe)") {
		fmt.Println(string(body)) // Print original body for debugging
		panic("Profile Name 'TestPersona (John Doe)' not found in jobs dropdown")
	}

	fmt.Println("Verification Successful: Profile Name persisted and displayed.")
}
