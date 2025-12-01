package main

import (
	"bytes"
	"fmt"
	"io"
	"io/ioutil"
	"mime/multipart"
	"net/http"
	"strings"
)

const baseURL = "http://localhost:8080"

func main() {
	// 1. Create CSV Content
	csvContent := `Title,Company,URL
BulkJob1,BulkCorp1,http://bulk1.com
BulkJob2,BulkCorp2,http://bulk2.com`

	// 2. Create Multipart Request
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, err := writer.CreateFormFile("file", "jobs.csv")
	if err != nil {
		panic(err)
	}
	io.Copy(part, strings.NewReader(csvContent))
	writer.Close()

	req, err := http.NewRequest("POST", baseURL+"/jobs/upload", body)
	if err != nil {
		panic(err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	// 3. Send Request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		panic(err)
	}
	resp.Body.Close()

	// 4. Verify Jobs Exist
	resp, err = http.Get(baseURL + "/jobs")
	if err != nil {
		panic(err)
	}
	respBody, _ := ioutil.ReadAll(resp.Body)
	resp.Body.Close()

	if !strings.Contains(string(respBody), "BulkJob1") {
		panic("BulkJob1 not found")
	}
	if !strings.Contains(string(respBody), "BulkJob2") {
		panic("BulkJob2 not found")
	}

	fmt.Println("Verification Successful: Bulk jobs uploaded.")
}
