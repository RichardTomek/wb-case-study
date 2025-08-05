package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/uuid"
)

var (
	binary_path = "./main"
	db_path     = "case.db"
	port        = "8080"
)

// If there is no binary to run the actual app, build one
func buildBinary() error {
	cmd := exec.Command("go", "build", "-o", binary_path, ".")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Dir = filepath.Dir(".")
	return cmd.Run()
}

// Integrationtes will run the actual microservice as it would normally run in production
// and then using http request tests both GET/POST endpoints
func TestIntegration(t *testing.T) {
	// Check for runnable binary to test
	if _, err := os.Stat(binary_path); os.IsNotExist(err) {
		t.Log("Binary not found, building...")
		if err := buildBinary(); err != nil {
			t.Fatalf("Failed to build binary: %v", err)
		}
	}

	// Delete the DB for fresh start, in production these would be differentiated ofc
	_ = os.Remove(db_path)

	// Run the app to test
	t.Log("Running app")
	cmd := exec.Command(binary_path)
	cmd.Env = append(os.Environ(),
		fmt.Sprintf("DB_PATH=%s", db_path),
		fmt.Sprintf("PORT=%s", port))
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Start(); err != nil {
		t.Fatalf("Failed to start app: %v", err)
	}
	defer func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		_ = os.Remove(db_path)
	}()

	time.Sleep(2 * time.Second)

	payload := User{
		ExternalID:  uuid.New().String(),
		Name:        "Jane Doe",
		Email:       "jd@casetest.com",
		DateOfBirth: time.Now().AddDate(-30, 0, 0),
	}
	payload_marshalled, _ := json.Marshal(payload)

	t.Log("Testing POST")
	resp, err := http.Post("http://localhost:8080/save", "application/json", bytes.NewBuffer(payload_marshalled))
	if err != nil {
		t.Fatalf("POST /save failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("Unexpected status code %d: %s", resp.StatusCode, body)
	}

	t.Log("Testing GET")
	getResp, err := http.Get(fmt.Sprintf("%s/%s", "http://localhost:8080", payload.ExternalID))
	if err != nil {
		t.Fatalf("GET failed: %v", err)
	}
	defer getResp.Body.Close()

	if getResp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(getResp.Body)
		t.Fatalf("GET returned %d: %s", getResp.StatusCode, body)
	}

	var output User
	if err := json.NewDecoder(getResp.Body).Decode(&output); err != nil {
		t.Fatalf("Failed to decode response JSON: %v", err)
	}

	if output.Name != payload.Name || output.Email != payload.Email {
		t.Errorf("Returned data does not match. Got: %+v", output)
	}
}
