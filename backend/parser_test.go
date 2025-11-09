package tests

import (
	"bytes"
	"encoding/json"
	"github.com/google/go-cmp/cmp"
	"os"
	"test/decoder"
	"test/parser"
	"testing"
)

func TestParser1(t *testing.T) {
	var payloadBuffer bytes.Buffer
	var resultBuffer bytes.Buffer

	payloadFile, err := os.Open("testdata/TestDecoder1Payload.txt")
	if err != nil {
		t.Errorf("Error opening payload file: %v", err)
	}
	defer payloadFile.Close()

	if _, err = payloadBuffer.ReadFrom(payloadFile); err != nil {
		t.Errorf("Error reading payload file: %v", err)
	}
	d := decoder.NewDecoder(payloadBuffer)
	result, err := d.Decode()
	if err != nil {
		t.Errorf("Error decoding GWT-RPC payload: %v", err)
	}

	objects, err := parser.SimplifyDecodedObject(result)
	if err != nil {
		t.Errorf("Error parsing decoded objects: %v", err)
	}

	var resultObject interface{}
	jsonString, err := json.MarshalIndent(objects, "", "  ")
	if err != nil {
		t.Errorf("Error marshaling result to JSON string: %v", err)
	}
	if err := json.Unmarshal(jsonString, &resultObject); err != nil {
		t.Errorf("Error unmarshaling result JSON string: %v", err)
	}

	err = os.WriteFile("testdata/TestParser1Output.json", jsonString, 0644)
	if err != nil {
		t.Errorf("Error writing output JSON file: %v", err)
	}

	resultFile, err := os.Open("testdata/TestParser1Result.json")
	if err != nil {
		t.Errorf("Error opening result file: %v", err)
	}
	defer resultFile.Close()

	if _, err = resultBuffer.ReadFrom(resultFile); err != nil {
		t.Errorf("Error reading result file: %v", err)
	}

	var expectedObject interface{}
	if err := json.Unmarshal(resultBuffer.Bytes(), &expectedObject); err != nil {
		t.Errorf("Error unmarshaling expected result: %v", err)
	}

	if diff := cmp.Diff(expectedObject, resultObject); diff != "" {
		t.Errorf("Decoder result mismatch (-want +got):\n%s", diff)
	}
}

func TestParser2(t *testing.T) {
	var payloadBuffer bytes.Buffer
	var resultBuffer bytes.Buffer

	payloadFile, err := os.Open("testdata/TestDecoder2Payload.txt")
	if err != nil {
		t.Errorf("Error opening payload file: %v", err)
	}
	defer payloadFile.Close()

	if _, err = payloadBuffer.ReadFrom(payloadFile); err != nil {
		t.Errorf("Error reading payload file: %v", err)
	}
	d := decoder.NewDecoder(payloadBuffer)
	result, err := d.Decode()
	if err != nil {
		t.Errorf("Error decoding GWT-RPC payload: %v", err)
	}

	objects, err := parser.SimplifyDecodedObject(result)
	if err != nil {
		t.Errorf("Error parsing decoded objects: %v", err)
	}

	var resultObject interface{}
	jsonString, err := json.MarshalIndent(objects, "", "  ")
	if err != nil {
		t.Errorf("Error marshaling result to JSON string: %v", err)
	}
	if err := json.Unmarshal(jsonString, &resultObject); err != nil {
		t.Errorf("Error unmarshaling result JSON string: %v", err)
	}

	err = os.WriteFile("testdata/TestParser2Output.json", jsonString, 0644)
	if err != nil {
		t.Errorf("Error writing output JSON file: %v", err)
	}

	resultFile, err := os.Open("testdata/TestParser2Result.json")
	if err != nil {
		t.Errorf("Error opening result file: %v", err)
	}
	defer resultFile.Close()

	if _, err = resultBuffer.ReadFrom(resultFile); err != nil {
		t.Errorf("Error reading result file: %v", err)
	}

	var expectedObject interface{}
	if err := json.Unmarshal(resultBuffer.Bytes(), &expectedObject); err != nil {
		t.Errorf("Error unmarshaling expected result: %v", err)
	}

	if diff := cmp.Diff(expectedObject, resultObject); diff != "" {
		t.Errorf("Decoder result mismatch (-want +got):\n%s", diff)
	}
}

func TestParser3(t *testing.T) {
	var payloadBuffer bytes.Buffer
	var resultBuffer bytes.Buffer

	payloadFile, err := os.Open("testdata/TestDecoder3Payload.txt")
	if err != nil {
		t.Errorf("Error opening payload file: %v", err)
	}
	defer payloadFile.Close()

	if _, err = payloadBuffer.ReadFrom(payloadFile); err != nil {
		t.Errorf("Error reading payload file: %v", err)
	}
	d := decoder.NewDecoder(payloadBuffer)
	result, err := d.Decode()
	if err != nil {
		t.Errorf("Error decoding GWT-RPC payload: %v", err)
	}

	objects, err := parser.SimplifyDecodedObject(result)
	if err != nil {
		t.Errorf("Error parsing decoded objects: %v", err)
	}

	var resultObject interface{}
	jsonString, err := json.MarshalIndent(objects, "", "  ")
	if err != nil {
		t.Errorf("Error marshaling result to JSON string: %v", err)
	}
	if err := json.Unmarshal(jsonString, &resultObject); err != nil {
		t.Errorf("Error unmarshaling result JSON string: %v", err)
	}

	err = os.WriteFile("testdata/TestParser3Output.json", jsonString, 0644)
	if err != nil {
		t.Errorf("Error writing output JSON file: %v", err)
	}

	resultFile, err := os.Open("testdata/TestParser3Result.json")
	if err != nil {
		t.Errorf("Error opening result file: %v", err)
	}
	defer resultFile.Close()

	if _, err = resultBuffer.ReadFrom(resultFile); err != nil {
		t.Errorf("Error reading result file: %v", err)
	}

	var expectedObject interface{}
	if err := json.Unmarshal(resultBuffer.Bytes(), &expectedObject); err != nil {
		t.Errorf("Error unmarshaling expected result: %v", err)
	}

	if diff := cmp.Diff(expectedObject, resultObject); diff != "" {
		t.Errorf("Decoder result mismatch (-want +got):\n%s", diff)
	}
}
