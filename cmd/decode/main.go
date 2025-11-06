package main

import (
	"bytes"
	"fmt"
	"os"
	"test/decoder"
)

func main() {
	// Placeholder for your GWT-RPC payload.
	// Replace the content of this string with the actual payload you want to decode.
	// The provided payload is a simplified example for demonstration.

	var gwtPayloadBuffer bytes.Buffer

	arguments := os.Args[1:]

	f, err := os.Open(arguments[0])
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}
	defer f.Close()

	_, err = gwtPayloadBuffer.ReadFrom(f)
	if err != nil {
		fmt.Println("Error reading file:", err)
		return
	}

	// The GWT-RPC response is often prefixed with //OK or //EX.
	// We need to remove this prefix before parsing.

	decoder := decoder.NewDecoder(gwtPayloadBuffer)
	_, err = decoder.Decode()
	if err != nil {
		fmt.Println("Error decoding GWT-RPC payload:", err)
		return
	}

	// Print the decoded results.
	// The structure of the 'results' slice will mirror the structure
	// of the Java objects serialized in the original payload.
	fmt.Println("Successfully decoded payload")
	// for i, result := range results {
	// 	fmt.Printf("Object %d: %v (Type: %T)\n", i, result, result)
	// }
}
