package main

import (
	"bytes"
	"fmt"
	"os"

	"github.com/OMikkel/au-timetable-app/backend/pkg/gwtrpc/decoder"
)

func main() {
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

	d := decoder.NewDecoder(gwtPayloadBuffer)
	_, err = d.Decode()
	if err != nil {
		fmt.Println("Error decoding GWT-RPC payload:", err)
		return
	}

	fmt.Println("GWT-RPC payload successfully decoded!")
}
