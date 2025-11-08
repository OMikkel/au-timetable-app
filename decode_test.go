package tests

import (
	"bytes"
	"encoding/json"
	"os"
	"test/decoder"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestDecoder1(t *testing.T) {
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

	var resultObject interface{}
	jsonString, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		t.Errorf("Error marshaling result to JSON string: %v", err)
	}
	if err := json.Unmarshal([]byte(jsonString), &resultObject); err != nil {
		t.Errorf("Error unmarshaling result JSON string: %v", err)
	}

	err = os.WriteFile("testdata/TestDecoder1Output.json", jsonString, 0644)
	if err != nil {
		t.Errorf("Error writing output JSON file: %v", err)
	}

	resultFile, err := os.Open("testdata/TestDecoder1Result.json")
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

func TestDecoder2(t *testing.T) {
	var payloadBuffer bytes.Buffer
	var resultBuffer bytes.Buffer

	payloadFile, err := os.Open("testdata/TestDecoder2Payload.txt")
	if err != nil {
		t.Errorf("Error opening payload file: %v", err)
		return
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

	var resultObject interface{}
	jsonString, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		t.Errorf("Error marshaling result to JSON string: %v", err)
	}
	if err := json.Unmarshal([]byte(jsonString), &resultObject); err != nil {
		t.Errorf("Error unmarshaling result JSON string: %v", err)
	}

	err = os.WriteFile("testdata/TestDecoder2Output.json", jsonString, 0644)
	if err != nil {
		t.Errorf("Error writing output JSON file: %v", err)
	}

	resultFile, err := os.Open("testdata/TestDecoder2Result.json")
	if err != nil {
		t.Errorf("Error opening result file: %v", err)
		return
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

func TestDecoder3(t *testing.T) {
	var payloadBuffer bytes.Buffer
	var resultBuffer bytes.Buffer

	payloadFile, err := os.Open("testdata/TestDecoder3Payload.txt")
	if err != nil {
		t.Errorf("Error opening payload file: %v", err)
		return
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

	var resultObject interface{}
	jsonString, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		t.Errorf("Error marshaling result to JSON string: %v", err)
	}
	if err := json.Unmarshal([]byte(jsonString), &resultObject); err != nil {
		t.Errorf("Error unmarshaling result JSON string: %v", err)
	}

	err = os.WriteFile("testdata/TestDecoder3Output.json", jsonString, 0644)
	if err != nil {
		t.Errorf("Error writing output JSON file: %v", err)
	}

	resultFile, err := os.Open("testdata/TestDecoder3Result.json")
	if err != nil {
		t.Errorf("Error opening result file: %v", err)
		return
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

func TestDecoder4(t *testing.T) {
	var payloadBuffer bytes.Buffer
	var resultBuffer bytes.Buffer

	payloadFile, err := os.Open("testdata/TestDecoder4Payload.txt")
	if err != nil {
		t.Errorf("Error opening payload file: %v", err)
		return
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

	var resultObject interface{}
	jsonString, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		t.Errorf("Error marshaling result to JSON string: %v", err)
	}
	if err := json.Unmarshal([]byte(jsonString), &resultObject); err != nil {
		t.Errorf("Error unmarshaling result JSON string: %v", err)
	}

	err = os.WriteFile("testdata/TestDecoder4Output.json", jsonString, 0644)
	if err != nil {
		t.Errorf("Error writing output JSON file: %v", err)
	}

	resultFile, err := os.Open("testdata/TestDecoder4Result.json")
	if err != nil {
		t.Errorf("Error opening result file: %v", err)
		return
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
