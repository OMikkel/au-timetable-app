package decoder_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/OMikkel/au-timetable-app/backend/pkg/gwtrpc/decoder"
	"github.com/google/go-cmp/cmp"
)

var testDataDir = "../../../testdata"

func TestDecoder1(t *testing.T) {
	var payloadBuffer bytes.Buffer
	var resultBuffer bytes.Buffer

	payloadFile, err := os.Open(filepath.Join(testDataDir, "TestDecoder1Payload.txt"))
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

	err = os.WriteFile(filepath.Join(testDataDir, "TestDecoder1Output.json"), jsonString, 0644)
	if err != nil {
		t.Errorf("Error writing output JSON file: %v", err)
	}

	resultFile, err := os.Open(filepath.Join(testDataDir, "TestDecoder1Result.json"))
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

	payloadFile, err := os.Open(filepath.Join(testDataDir, "TestDecoder2Payload.txt"))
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

	err = os.WriteFile(filepath.Join(testDataDir, "TestDecoder2Output.json"), jsonString, 0644)
	if err != nil {
		t.Errorf("Error writing output JSON file: %v", err)
	}

	resultFile, err := os.Open(filepath.Join(testDataDir, "TestDecoder2Result.json"))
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

	payloadFile, err := os.Open(filepath.Join(testDataDir, "TestDecoder3Payload.txt"))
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

	err = os.WriteFile(filepath.Join(testDataDir, "TestDecoder3Output.json"), jsonString, 0644)
	if err != nil {
		t.Errorf("Error writing output JSON file: %v", err)
	}

	resultFile, err := os.Open(filepath.Join(testDataDir, "TestDecoder3Result.json"))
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

	payloadFile, err := os.Open(filepath.Join(testDataDir, "TestDecoder4Payload.txt"))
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

	err = os.WriteFile(filepath.Join(testDataDir, "TestDecoder4Output.json"), jsonString, 0644)
	if err != nil {
		t.Errorf("Error writing output JSON file: %v", err)
	}

	resultFile, err := os.Open(filepath.Join(testDataDir, "TestDecoder4Result.json"))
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
