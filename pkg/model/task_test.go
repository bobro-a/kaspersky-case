package model

import (
	"encoding/json"
	"testing"
)

func TestTaskJSONMarshal(t *testing.T) {
	task := &Task{
		ID:         "123",
		State:      Queued,
		Retries:    0,
		Payload:    "some-data",
		MaxRetries: 3,
	}

	jsonData, err := json.Marshal(task)
	if err != nil {
		t.Fatalf("Failed to marshal task to JSON: %v", err)
	}

	expectedJSON := `{"id":"123","State":"queued","Retries":0,"payload":"some-data","max_retries":3}`

	// Check if the marshaled JSON matches the expected string.
	if string(jsonData) != expectedJSON {
		t.Errorf("Marshaled JSON does not match expected output.\nExpected: %s\nGot:      %s", expectedJSON, string(jsonData))
	}
}

func TestTaskJSONUnmarshal(t *testing.T) {
	// The JSON string to unmarshal.
	jsonString := `{"id":"456","State":"running","Retries":1,"payload":"another-data","max_retries":5}`

	// Create an empty Task struct to hold the unmarshaled data.
	var task Task

	// Unmarshal the JSON string into the struct.
	err := json.Unmarshal([]byte(jsonString), &task)
	if err != nil {
		t.Fatalf("Failed to unmarshal JSON into task struct: %v", err)
	}

	// Check if the struct's fields were populated correctly.
	if task.ID != "456" {
		t.Errorf("Expected ID '456', but got '%s'", task.ID)
	}
	if task.State != Running {
		t.Errorf("Expected State 'running', but got '%s'", task.State)
	}
	if task.Retries != 1 {
		t.Errorf("Expected Retries '1', but got '%d'", task.Retries)
	}
	if task.Payload != "another-data" {
		t.Errorf("Expected Payload 'another-data', but got '%s'", task.Payload)
	}
	if task.MaxRetries != 5 {
		t.Errorf("Expected MaxRetries '5', but got '%d'", task.MaxRetries)
	}
}
