// Package parser
// This package is meant to parse the decoded objects from decoder.Decode()
// The goal is to transform the DecodedObjects into a transport ready json structure
// This involves removing all history indexes and removing the type prop from the object
package parser

import (
	"test/decoder"
)

func SimplifyDecodedObject(object interface{}) (interface{}, error) {
	//parsedObjects := make(map[string]interface{})

	//parsedObj, err := simplify(object)
	//if err != nil {
	//	return nil, err
	//}
	//parsedObjects["result"] = parsedObj
	//
	//return parsedObjects, nil

	return simplify(object)
}

func simplify(obj interface{}) (interface{}, error) {
	switch dataType := obj.(type) {
	case *decoder.DecodedObject:
		return simplify(dataType.Value)
	case map[string]interface{}:
		if _, hasType := dataType["type"]; hasType {
			if _, hasHistory := dataType["history"]; hasHistory {
				if value, hasValue := dataType["value"]; hasValue {
					return simplify(value)
				}
			}
		}
		simplifiedMap := make(map[string]interface{})
		for key, value := range dataType {
			simplifiedMap[key], _ = simplify(value)
		}
		return simplifiedMap, nil
	case []interface{}:
		simplifiedSlice := make([]interface{}, len(dataType))

		for i, value := range dataType {
			simplifiedSlice[i], _ = simplify(value)
		}

		return simplifiedSlice, nil

	default:
		return obj, nil
	}
}
