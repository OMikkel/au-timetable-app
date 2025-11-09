package decoder

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"
)

// DecodedObject is our new generic container for any complex GWT object.
// It provides the debugging information you requested.
type DecodedObject struct {
	// Type is the full Java class name of the object.
	Type string `json:"type"`

	// History contains the raw integer indices consumed from the GWT stream to build this object.
	History []int `json:"history"`

	// Value contains the actual data. It can be a map for an object,
	// a slice for a list, or a primitive value for enums.
	Value any `json:"value"`
}

// BackReference is a special type used in the JSON output to indicate
// that a value is a reference to an object that has already appeared.
type BackReference struct {
	IsBackReference bool `json:"isBackReference"`
	// Refers to the index in the decoder's internal object cache.
	CacheIndex int `json:"cacheIndex"`
}

type Decoder struct {
	payload     string
	cursor      int
	strings     []string
	indices     []int
	flags       int
	version     int
	objectCache []*DecodedObject
	debug       bool
}

func NewDecoder(payload bytes.Buffer) *Decoder {
	return &Decoder{
		payload:     payload.String(),
		cursor:      0,
		strings:     make([]string, 0),
		indices:     make([]int, 0),
		flags:       0,
		version:     0,
		objectCache: make([]*DecodedObject, 0),
		debug:       os.Getenv("DEVELOPMENT") == "true",
	}
}

func (d *Decoder) Decode() (any, error) {
	if after, ok := strings.CutPrefix(d.payload, "//OK"); ok {
		d.payload = after
	} else if after, ok := strings.CutPrefix(d.payload, "//EX"); ok {
		d.payload = after
	} else {
		return nil, fmt.Errorf("invalid GWT-RPC prefix")
	}

	var parsedResponse []interface{}
	if err := json.Unmarshal([]byte(d.payload), &parsedResponse); err != nil {
		return nil, fmt.Errorf("error unmarshalling JSON: %w", err)
	}

	// get version
	value, err := pop(&parsedResponse)
	if err != nil {
		return nil, fmt.Errorf("failed to pop version from parsed response")
	}
	d.version = int(value.(float64))
	if d.debug {
		println("GWT-RPC Version:", d.version)
	}

	// get flag
	value, err = pop(&parsedResponse)
	if err != nil {
		return nil, fmt.Errorf("failed to pop flag from parsed response")
	}
	d.flags = int(value.(float64))
	if d.debug {
		println("GWT-RPC Flags:", d.flags)
	}

	// get strings
	strings, err := pop(&parsedResponse)
	if err != nil {
		return nil, fmt.Errorf("failed to pop strings from parsed response")
	}
	if strSlice, ok := strings.([]interface{}); ok {
		for _, s := range strSlice {
			if str, ok := s.(string); ok {
				d.strings = append(d.strings, str)
			} else {
				return nil, fmt.Errorf("failed to assert string type for value %v", s)
			}
		}
	} else {
		return nil, fmt.Errorf("failed to assert []interface{} type for strings")
	}
	if d.debug {
		println("GWT-RPC Strings: ", len(d.strings))
	}

	for _, idx := range parsedResponse {
		if index, ok := idx.(float64); ok {
			d.indices = append(d.indices, int(index))
		} else {
			return nil, fmt.Errorf("failed to assert index type for value %v", idx)
		}
	}
	if d.debug {
		println("GWT-RPC Indices: ", len(d.indices))
	}

	d.cursor = len(d.indices) - 1
	if d.debug {
		println("Starting decode with cursor at:", d.cursor)
	}

	// var decodedObjects []Primitive

	// for d.cursor > 0 {
	// 	obj, err := d.extractObject()
	// 	if err != nil {
	// 		return nil, fmt.Errorf("decoding failed: %w", err)
	// 	}
	// 	println("Decoded object of type:", obj.Type)
	// 	println("with content:", fmt.Sprintf("%#v", obj))
	// 	decodedObjects = append(decodedObjects, obj)
	// }
	rootObject := d.extractObject()
	if d.debug {
		if jsonString, err := json.Marshal(rootObject); err == nil {
			fmt.Println("Final decoded object JSON string length:", len(jsonString))
			fmt.Printf("Final decoded object JSON string preview: %s\n", string(jsonString))
		} else {
			return nil, fmt.Errorf("failed to marshal final object to JSON: %w", err)
		}
		prettyJSON, err := json.MarshalIndent(rootObject, "", "  ")
		if err == nil {
			fmt.Println("--- DECODED GWT-RPC PAYLOAD ---")
			fmt.Println(string(prettyJSON))
			fmt.Println("-------------------------------")
		}
	}

	return rootObject, nil
}

func (d *Decoder) extractObject() *DecodedObject {
	obj := &DecodedObject{}
	value := d.readValue()
	obj.History = []int{value}
	if value == 0 {
		obj.Type = "object"
		obj.Value = nil
		return obj
	}

	if value < 0 {
		cacheIndex := -value - 1
		if cacheIndex < 0 || cacheIndex >= len(d.objectCache) {
			log.Fatalf("invalid back reference index: %d\nAt cursor: %d\n", cacheIndex, d.cursor)
		}

		resObj := d.objectCache[cacheIndex]
		// Create a new DecodedObject to represent the back reference.

		return &DecodedObject{
			Type:    resObj.Type + ":back_reference",
			History: []int{value},
			Value:   resObj.Value,
		}
	}

	typeString := d.strings[value-1]

	var val any
	var history []int

	dataType := strings.Split(typeString, "/")[0]
	obj.Type = dataType

	d.objectCache = append(d.objectCache, obj)

	parts := strings.Split(dataType, "$")
	if len(parts) > 1 {
		dataType = parts[0]
	}

	var resObj *DecodedObject
	switch dataType {
	case "java.util.ArrayList", "java.util.LinkedHashSet":
		resObj = d.decodeList()
		history = resObj.History
		val = resObj.Value
	case "java.util.HashMap":
		resObj = d.decodeMap()
		history = resObj.History
		val = resObj.Value
	case "java.util.HashSet": // TODO: Not sure this is correct
		resObj = d.decodeList()
		history = resObj.History
		val = resObj.Value
	case "java.util.TreeSet":
		resObj = d.decodeTreeSet()
		history = resObj.History
		val = resObj.Value
	case "nl.eveoh.mytimetable.web.gwt.shared.gdto.TimetableGDTO":
		resObj = d.decodeTimeTableGDTO()
		history = resObj.History
		val = resObj.Value
	case "nl.eveoh.mytimetable.web.gwt.shared.gdto.TimetableTypeGDTO":
		if partsLen := len(parts); partsLen == 1 {
			resObj = d.decodeTimeTableTypeGDTO()
			history = resObj.History
			val = resObj.Value
		} else {
			switch parts[1] {
			case "ChildEventSequenceFilterMode",
				"ChildOptionMode",
				"EventSequenceFilterMode",
				"EventTypeGroupFilterMode",
				"OptionMode",
				"SearchMatchMode":
				resObj = d.getNextBool()
				history = resObj.History
				val = resObj.Value
			default:
				log.Fatalf("Encountered unsupported nested type: %s\nAt cursor: %d\n", dataType+"$"+parts[1], d.cursor)
			}
		}
	case "nl.eveoh.mytimetable.common.model.SearchMatchMode":
		resObj = d.getNextBool()
		history = resObj.History
		val = resObj.Value
	case "nl.eveoh.mytimetable.web.gwt.shared.gdto.EventGDTO":
		resObj = d.decodeEventGDTO()
		history = resObj.History
		val = resObj.Value
	case "nl.eveoh.mytimetable.web.gwt.shared.gdto.DepartmentGDTO":
		resObj = d.decodeDepartmentGDTO()
		history = resObj.History
		val = resObj.Value
	case "nl.eveoh.mytimetable.web.gwt.shared.gdto.DateTimeGDTO":
		resObj = d.decodeDateTimeGDTO()
		history = resObj.History
		val = resObj.Value
	case "nl.eveoh.mytimetable.web.gwt.shared.gdto.AbstractEntityGDTOComparator":
		val = make(map[string]any)
		history = make([]int, 0)
		return obj
	case "nl.eveoh.mytimetable.web.gwt.shared.gdto.LocationGDTO":
		resObj = d.decodeLocationGDTO()
		history = resObj.History
		val = resObj.Value
	case "nl.eveoh.mytimetable.web.gwt.shared.gdto.EventTypeGDTO":
		resObj = d.decodeEventTypeGDTO()
		history = resObj.History
		val = resObj.Value
	case "nl.eveoh.mytimetable.web.gwt.shared.gdto.EventTypeGroupGDTO":
		resObj = d.decodeEventTypeGroupGDTO()
		history = resObj.History
		val = resObj.Value
	case "nl.eveoh.threetengwt.OffsetDateTime":
		resObj = d.decodeOffsetDateTime()
		history = resObj.History
		val = resObj.Value
	case "nl.eveoh.threetengwt.LocalDateTime":
		resObj = d.decodeLocalDateTime()
		history = resObj.History
		val = resObj.Value
	case "nl.eveoh.threetengwt.ZoneOffset":
		resObj = d.getNextInt()
		history = resObj.History
		val = resObj.Value
	case "nl.eveoh.threetengwt.LocalDate":
		resObj = d.decodeLocalDate()
		history = resObj.History
		val = resObj.Value
	case "nl.eveoh.threetengwt.LocalTime":
		resObj = d.decodeLocalTime()
		history = resObj.History
		val = resObj.Value
	case "nl.eveoh.mytimetable.common.model.Color":
		fields := make(map[string]any)
		history = make([]int, 0)
		fields["blue"] = d.getNextInt()
		fields["green"] = d.getNextInt()
		fields["red"] = d.getNextInt()
		val = fields
	case "java.lang.String":
		resObj = d.getNextString()
		history = resObj.History
		val = resObj.Value
	case "java.lang.Integer", "int":
		resObj = d.getNextInt()
		history = resObj.History
		val = resObj.Value
	case "java.lang.Boolean", "boolean":
		resObj = d.getNextBool()
		history = resObj.History
		val = resObj.Value
	default:
		log.Fatalf("Encountered unsupported type: %s\nAt cursor: %d\n", dataType, d.cursor)
	}

	obj.Value = val
	obj.History = append(obj.History, history...)

	return obj
}

func (d *Decoder) decodeList() *DecodedObject {
	obj := d.getNextRawValue()
	obj.Type = "list"

	size, ok := obj.Value.(int)
	if !ok {
		log.Fatalf("invalid type for list size: %v\nAt cursor: %d\n", obj.Value, d.cursor)
	}

	list := make([]any, size)
	for i := 0; i < size; i++ {
		element := d.extractObject()
		list[i] = element
	}
	obj.Value = list
	return obj
}

func (d *Decoder) decodeMap() *DecodedObject {
	obj := d.getNextRawValue()
	obj.Type = "hash_map"

	size, ok := obj.Value.(int)
	if !ok {
		log.Fatalf("invalid type for map size: %v\nAt cursor: %d\n", obj.Value, d.cursor)
	}

	hMap := make(map[string]any, size)
	for i := 0; i < size; i++ {
		keyObj := d.extractObject()
		keyValue, ok := keyObj.Value.(string)
		if !ok {
			log.Fatalf("invalid type for map key: %v\nAt cursor: %d\n", keyObj.Value, d.cursor)
		}
		val := d.extractObject()

		// GWT Map keys are typically strings.
		hMap[keyValue] = val
	}
	obj.Value = hMap
	return obj
}

func (d *Decoder) decodeTreeSet() *DecodedObject {
	_ = d.extractObject()
	obj := d.getNextRawValue()
	obj.Type = "tree_set"
	size, ok := obj.Value.(int)
	if !ok {
		log.Fatalf("invalid type for treeset size: %v\nAt cursor: %d\n", obj.Value, d.cursor)
	}
	elements := make([]any, size)
	for i := 0; i < size; i++ {
		element := d.extractObject()
		elements[i] = element
	}
	obj.Value = elements
	return obj
}

func (d *Decoder) decodeTimeTableGDTO() *DecodedObject {
	fields := make(map[string]any)
	history := make([]int, 0)

	// Fields are serialized in reverse order of their declaration in the Java class.
	// We decode them by recursively calling extractObject.
	fields["TimetableTypeGDTO"] = d.extractObject()
	fields["object1"] = d.extractObject()
	fields["object2"] = d.extractObject()
	fields["object3"] = d.extractObject()
	fields["hashMap"] = d.extractObject()
	fields["string1"] = d.getNextString()
	fields["string2"] = d.getNextString()
	fields["string3"] = d.getNextString()

	// This function doesn't consume an index itself, its children do.
	// The history is implicitly collected by the children.
	return &DecodedObject{
		Type:    "nl.eveoh.mytimetable.web.gwt.shared.gdto.TimetableGDTO",
		History: history,
		Value:   fields,
	}
}

func (d *Decoder) decodeTimeTableTypeGDTO() *DecodedObject {
	fields := make(map[string]any)

	fields["childEventSequenceFilterMode"] = d.extractObject()
	fields["childOptionMode"] = d.extractObject()
	fields["eventSequenceFilterMode"] = d.extractObject()
	fields["eventTypeGroupFilterMode"] = d.extractObject()
	fields["string1"] = d.getNextString()
	fields["roomNumber"] = d.getNextString()
	fields["string3"] = d.getNextString()
	fields["optionMode"] = d.extractObject()
	fields["bool1"] = d.getNextBool()
	fields["bool2"] = d.getNextBool()
	fields["object1"] = d.extractObject()
	fields["searchMatchMode"] = d.extractObject()
	fields["int1"] = d.getNextInt()
	fields["bool3"] = d.getNextBool()
	fields["bool4"] = d.getNextBool()
	fields["bool5"] = d.getNextBool()
	fields["linkedHashSet"] = d.extractObject()
	fields["int2"] = d.getNextInt()

	return &DecodedObject{
		Type:    "nl.eveoh.mytimetable.web.gwt.shared.gdto.TimetableTypeGDTO",
		History: []int{},
		Value:   fields,
	}
}

func (d *Decoder) decodeEventGDTO() *DecodedObject {
	fields := make(map[string]any)
	history := make([]int, 0)

	// Fields are serialized in reverse order of their declaration in the Java class.
	// We decode them by recursively calling extractObject.
	fields["object1"] = d.extractObject()
	fields["object2"] = d.extractObject()
	fields["department"] = d.extractObject()
	fields["object3"] = d.extractObject()

	fields["endDate"] = d.extractObject()
	fields["object4"] = d.extractObject()

	fields["object2"] = d.extractObject()
	fields["string1"] = d.getNextString()

	fields["object4"] = d.extractObject()
	fields["object5"] = d.extractObject()
	fields["object6"] = d.extractObject()
	fields["object7"] = d.extractObject()
	fields["courseId"] = d.getNextString()

	fields["object5"] = d.extractObject()
	fields["object6"] = d.extractObject()
	fields["notes"] = d.getNextString()
	fields["boolean1"] = d.getNextBool()
	fields["boolean2"] = d.getNextBool()
	fields["boolean3"] = d.getNextBool()
	fields["object8"] = d.extractObject()
	fields["object9"] = d.extractObject()
	fields["object10"] = d.extractObject()
	fields["object11"] = d.extractObject()
	fields["startDate"] = d.extractObject()
	fields["object12"] = d.extractObject()
	fields["object13"] = d.extractObject()
	fields["eventType"] = d.extractObject()
	fields["object14"] = d.extractObject()
	fields["object15"] = d.extractObject()
	fields["string2"] = d.getNextString()
	fields["object16"] = d.extractObject()
	fields["string1"] = d.getNextString()

	// This function doesn't consume an index itself, its children do.
	// The history is implicitly collected by the children.
	return &DecodedObject{
		Type:    "nl.eveoh.mytimetable.web.gwt.shared.gdto.EventGDTO",
		History: history,
		Value:   fields,
	}
}

func (d *Decoder) decodeDepartmentGDTO() *DecodedObject {
	fields := make(map[string]any)
	history := make([]int, 0)

	// Fields are serialized in reverse order of their declaration in the Java class.
	// We decode them by recursively calling extractObject.
	fields["object1"] = d.extractObject()
	fields["string1"] = d.getNextString()
	fields["string2"] = d.getNextString()
	fields["string3"] = d.getNextString()

	// This function doesn't consume an index itself, its children do.
	// The history is implicitly collected by the children.
	return &DecodedObject{
		Type:    "nl.eveoh.mytimetable.web.gwt.shared.gdto.DepartmentGDTO",
		History: history,
		Value:   fields,
	}
}

func (d *Decoder) decodeDateTimeGDTO() *DecodedObject {
	fields := make(map[string]any)
	history := make([]int, 0)

	// Fields are serialized in reverse order of their declaration in the Java class.
	// We decode them by recursively calling extractObject.
	fields["object1"] = d.extractObject()
	fields["offsetDate"] = d.extractObject()

	// This function doesn't consume an index itself, its children do.
	// The history is implicitly collected by the children.
	return &DecodedObject{
		Type:    "nl.eveoh.mytimetable.web.gwt.shared.gdto.DateTimeGDTO",
		History: history,
		Value:   fields,
	}
}

func (d *Decoder) decodeOffsetDateTime() *DecodedObject {
	fields := make(map[string]any)
	history := make([]int, 0)

	// Fields are serialized in reverse order of their declaration in the Java class.
	// We decode them by recursively calling extractObject.
	fields["localDateTime"] = d.extractObject()
	fields["zoneOffset"] = d.extractObject()

	// This function doesn't consume an index itself, its children do.
	// The history is implicitly collected by the children.
	return &DecodedObject{
		Type:    "nl.eveoh.threetengwt.OffsetDateTime",
		History: history,
		Value:   fields,
	}
}

func (d *Decoder) decodeLocalDateTime() *DecodedObject {
	fields := make(map[string]any)
	history := make([]int, 0)

	// Fields are serialized in reverse order of their declaration in the Java class.
	// We decode them by recursively calling extractObject.
	fields["localDate"] = d.extractObject()
	fields["localTime"] = d.extractObject()

	// This function doesn't consume an index itself, its children do.
	// The history is implicitly collected by the children.
	return &DecodedObject{
		Type:    "nl.eveoh.threetengwt.LocalDateTime",
		History: history,
		Value:   fields,
	}
}

func (d *Decoder) decodeLocalDate() *DecodedObject {
	fields := make(map[string]any)
	history := make([]int, 0)

	// Fields are serialized in reverse order of their declaration in the Java class.
	// We decode them by recursively calling extractObject.
	fields["day"] = d.getNextInt()
	fields["month"] = d.getNextInt()
	fields["year"] = d.getNextInt()

	// This function doesn't consume an index itself, its children do.
	// The history is implicitly collected by the children.
	return &DecodedObject{
		Type:    "nl.eveoh.threetengwt.LocalDate",
		History: history,
		Value:   fields,
	}
}

func (d *Decoder) decodeLocalTime() *DecodedObject {
	fields := make(map[string]any)
	history := make([]int, 0)

	// Fields are serialized in reverse order of their declaration in the Java class.
	// We decode them by recursively calling extractObject.
	fields["hour"] = d.getNextInt()
	fields["minute"] = d.getNextInt()
	fields["second"] = d.getNextInt()

	// This function doesn't consume an index itself, its children do.
	// The history is implicitly collected by the children.
	return &DecodedObject{
		Type:    "nl.eveoh.threetengwt.LocalTime",
		History: history,
		Value:   fields,
	}
}

func (d *Decoder) decodeLocationGDTO() *DecodedObject {
	fields := make(map[string]any)
	history := make([]int, 0)

	// Fields are serialized in reverse order of their declaration in the Java class.
	// We decode them by recursively calling extractObject.
	fields["object1"] = d.extractObject()
	fields["object2"] = d.extractObject()
	fields["object3"] = d.extractObject()
	fields["string1"] = d.getNextString()
	fields["string2"] = d.getNextString()
	fields["string3"] = d.getNextString()

	// This function doesn't consume an index itself, its children do.
	// The history is implicitly collected by the children.
	return &DecodedObject{
		Type:    "nl.eveoh.mytimetable.web.gwt.shared.gdto.LocationGDTO",
		History: history,
		Value:   fields,
	}
}

func (d *Decoder) decodeEventTypeGDTO() *DecodedObject {
	fields := make(map[string]any)
	history := make([]int, 0)

	// Fields are serialized in reverse order of their declaration in the Java class.
	// We decode them by recursively calling extractObject.
	fields["color"] = d.extractObject()
	fields["group"] = d.extractObject()
	fields["object1"] = d.extractObject()
	fields["string1"] = d.getNextString()
	fields["string2"] = d.getNextString()
	fields["string3"] = d.getNextString()

	// This function doesn't consume an index itself, its children do.
	// The history is implicitly collected by the children.
	return &DecodedObject{
		Type:    "nl.eveoh.mytimetable.web.gwt.shared.gdto.EventTypeGDTO",
		History: history,
		Value:   fields,
	}
}

func (d *Decoder) decodeEventTypeGroupGDTO() *DecodedObject {
	fields := make(map[string]any)
	history := make([]int, 0)

	// Fields are serialized in reverse order of their declaration in the Java class.
	// We decode them by recursively calling extractObject.
	fields["object1"] = d.extractObject()
	fields["string1"] = d.getNextString()
	fields["object2"] = d.extractObject()
	fields["string2"] = d.getNextString()

	// This function doesn't consume an index itself, its children do.
	// The history is implicitly collected by the children.
	return &DecodedObject{
		Type:    "nl.eveoh.mytimetable.web.gwt.shared.gdto.EventTypeGroupGDTO",
		History: history,
		Value:   fields,
	}
}

func (d *Decoder) getNextRawValue() *DecodedObject {
	value := d.indices[d.cursor]
	d.cursor--
	return &DecodedObject{
		Type:    "raw_value",
		History: []int{value},
		Value:   value,
	}
}

func (d *Decoder) getNextString() *DecodedObject {
	obj := d.getNextRawValue()
	obj.Type = "string"
	if obj.Value == 0 {
		obj.Value = nil
		return obj
	}
	value, ok := obj.Value.(int)
	if !ok {
		log.Fatalf("invalid type for string index: %v\nAt cursor: %d\n", obj.Value, d.cursor)
	}
	obj.Value = d.strings[value-1]
	return obj
}

func (d *Decoder) getNextInt() *DecodedObject {
	obj := d.getNextRawValue()
	obj.Type = "int"
	return obj
}

func (d *Decoder) getNextBool() *DecodedObject {
	obj := d.getNextRawValue()
	obj.Type = "boolean"

	value, ok := obj.Value.(int)
	if !ok {
		log.Fatalf("invalid type for boolean value: %v\nAt cursor: %d\n", obj.Value, d.cursor)
	}

	obj.Value = value == 1
	return obj
}

// type ArrayList struct {
// 	History []int       `json:"history"`
// 	Value   []Primitive `json:"value"`
// }

// type HashMap struct {
// 	History []int                `json:"history"`
// 	Entries map[string]Primitive `json:"entries"`
// }

// type LinkedHashSet struct {
// 	History  []int       `json:"history"`
// 	Elements []Primitive `json:"elements"`
// }

// type Class struct {
// 	Name       string               `json:"name"`
// 	Properties map[string]Primitive `json:"properties"`
// }

// type Primitive struct {
// 	Type    string `json:"type"`
// 	History []int  `json:"history"`
// 	Value   any    `json:"value"`
// }

// type OpaqueObject struct {
// 	Info string `json:"info"`
// }

// type TimetableGDTO struct {
// 	History           []int     `json:"history"`
// 	TimetableTypeGDTO Primitive `json:"TimetableTypeGDTO"`
// 	Prop1             Primitive `json:"prop1"`
// 	Prop2             Primitive `json:"prop2"`
// 	Prop3             Primitive `json:"prop3"`
// 	Prop4             Primitive `json:"prop4"`
// 	Prop5             Primitive `json:"prop5"`
// 	Prop6             Primitive `json:"prop6"`
// 	Prop7             Primitive `json:"prop7"`
// }

// type TimetableTypeGDTO struct {
// 	History                      []int     `json:"history"`
// 	ChildEventSequenceFilterMode Primitive `json:"childEventSequenceFilterMode"`
// 	ChildOptionMode              Primitive `json:"childOptionMode"`
// 	SequenceFilterMode           Primitive `json:"sequenceFilterMode"`
// 	EventTypeGroupMode           Primitive `json:"eventTypeGroupMode"`
// 	Prop1                        Primitive `json:"prop1"`
// 	Prop2                        Primitive `json:"prop2"`
// 	Prop3                        Primitive `json:"prop3"`
// 	OptionMode                   Primitive `json:"optionMode"`
// 	Prop4                        Primitive `json:"prop4"`
// 	Prop5                        Primitive `json:"prop5"`
// 	Prop6                        Primitive `json:"prop6"`
// 	SearchMatchMode              Primitive `json:"searchMatchMode"`
// 	Prop7                        Primitive `json:"prop7"`
// 	Prop8                        Primitive `json:"prop8"`
// 	Prop9                        Primitive `json:"prop9"`
// 	Prop10                       Primitive `json:"prop10"`
// 	Prop11                       Primitive `json:"prop11"`
// 	Prop12                       Primitive `json:"prop12"`
// }

// func (d *Decoder) extractObject() (Primitive, error) {
// 	// pop the next index to determine the type of the object
// 	value := d.indices[d.cursor]
// 	d.cursor--
// 	if value == 0 {
// 		// if the value is 0, we have assume a null object
// 		return Primitive{Type: "null", History: []int{0}, Value: nil}, nil
// 	}

// 	if value < 0 {
// 		return Primitive{Type: "negative_index", History: []int{value}, Value: nil}, nil
// 	}

// 	stringValue := d.strings[value-1]
// 	dataType := strings.Split(stringValue, "/")[0]

// 	switch dataType {
// 	case "java.util.ArrayList":
// 		println("encountered java.util.ArrayList")
// 		indices := make([]int, 0, 2)
// 		obj := Primitive{Type: "java.util.ArrayList"}
// 		indices = append(indices, value)
// 		// Get the size of the list.
// 		size := d.indices[d.cursor]
// 		d.cursor--
// 		indices = append(indices, size)

// 		// Create a slice to hold the elements of this specific ArrayList.
// 		listContent := make([]Primitive, 0, size)
// 		for i := 0; i < size; i++ {
// 			// Recursively call extractObject to get the next element.
// 			element, err := d.extractObject()
// 			if err != nil {
// 				return Primitive{}, fmt.Errorf("failed to extract ArrayList element %d: %w", i, err)
// 			}
// 			listContent = append(listContent, element)
// 		}
// 		obj.Value = ArrayList{Value: listContent}
// 		obj.History = indices
// 		println("Extracted ArrayList of size:", size)
// 		return obj, nil
// 	case "nl.eveoh.mytimetable.web.gwt.shared.gdto.TimetableGDTO":
// 		println("encountered nl.eveoh.mytimetable.web.gwt.shared.gdto.TimetableGDTO")
// 		obj := Primitive{Type: "nl.eveoh.mytimetable.web.gwt.shared.gdto.TimetableGDTO", History: []int{value}}
// 		element, err := decodeTimeTableGDTO(d)
// 		if err != nil {
// 			return Primitive{}, fmt.Errorf("failed to decode TimetableGDTO: %w", err)
// 		}
// 		obj.Value = element
// 		println("Extracted TimetableGDTO with contents:", fmt.Sprintf("%#v", element))
// 		return obj, nil
// 	case "nl.eveoh.mytimetable.web.gwt.shared.gdto.TimetableTypeGDTO":
// 		println("encountered nl.eveoh.mytimetable.web.gwt.shared.gdto.TimetableTypeGDTO")
// 		obj := Primitive{Type: "nl.eveoh.mytimetable.web.gwt.shared.gdto.TimetableTypeGDTO"}

// 		element, err := d.extractObject()
// 		if err != nil {
// 			return Primitive{}, fmt.Errorf("failed to extract TimetableTypeGDTO content: %w", err)
// 		}
// 		obj.Value = element
// 		println("Extracted TimetableTypeGDTO with contents:", fmt.Sprintf("%#v", obj))
// 		return obj, nil
// 	case "nl.eveoh.mytimetable.web.gwt.shared.gdto.TimetableTypeGDTO$ChildEventSequenceFilterMode":
// 		println("encountered nl.eveoh.mytimetable.web.gwt.shared.gdto.TimetableTypeGDTO$ChildEventSequenceFilterMode")
// 		obj := Primitive{Type: "nl.eveoh.mytimetable.web.gwt.shared.gdto.TimetableTypeGDTO$ChildEventSequenceFilterMode", Value: "OPAQUE_OBJECT_NOT_PARSED"}

// 		println("Extracted TimetableTypeGDTO$ChildEventSequenceFilterMode with contents:", fmt.Sprintf("%#v", obj))
// 		return obj, nil
// 	case "nl.eveoh.mytimetable.web.gwt.shared.gdto.TimetableTypeGDTO$ChildOptionMode":
// 		println("encountered nl.eveoh.mytimetable.web.gwt.shared.gdto.TimetableTypeGDTO$ChildOptionMode")
// 		obj := Primitive{Type: "nl.eveoh.mytimetable.web.gwt.shared.gdto.TimetableTypeGDTO$ChildOptionMode", Value: "OPAQUE_OBJECT_NOT_PARSED"}

// 		println("Extracted TimetableTypeGDTO$ChildOptionMode with contents:", fmt.Sprintf("%#v", obj))
// 		return obj, nil
// 	default:
// 		println("encountered unsupported type:", dataType)
// 		return Primitive{Type: dataType, Value: "OPAQUE_OBJECT_NOT_PARSED"}, nil
// 	}
// }

// func decodeTimeTableGDTO(d *Decoder) (TimetableGDTO, error) {
// 	obj := TimetableGDTO{History: []int{}}

// 	element, err := decodeTimeTableTypeGDTO(d)
// 	if err != nil {
// 		return TimetableGDTO{}, fmt.Errorf("failed to decode TimetableTypeGDTO: %w", err)
// 	}
// 	obj.TimetableTypeGDTO = element

// 	value, index := d.getNextStringValue()
// 	obj.History = append(obj.History, index)
// 	obj.Prop1 = Primitive{Type: "object", Value: value}

// 	value, index = d.getNextStringValue()
// 	obj.History = append(obj.History, index)
// 	obj.Prop2 = Primitive{Type: "object", Value: value}

// 	value, index = d.getNextStringValue()
// 	obj.History = append(obj.History, index)
// 	obj.Prop3 = Primitive{Type: "object", Value: value}

// 	// decode HashMap for prop4
// 	dataType, index := d.getNextStringValue()
// 	obj.History = append(obj.History, index)
// 	size, index := d.getNextValue(0)
// 	obj.History = append(obj.History, index)
// 	println("Decoding", dataType, "for prop4 with size:", size)
// 	obj.Prop4 = Primitive{Type: "java.util.HashMap", Value: HashMap{Entries: make(map[string]Primitive)}}

// 	value, index = d.getNextStringValue()
// 	obj.History = append(obj.History, index)
// 	obj.Prop5 = Primitive{Type: "string", Value: value}

// 	value, index = d.getNextStringValue()
// 	obj.History = append(obj.History, index)
// 	obj.Prop6 = Primitive{Type: "string", Value: value}

// 	value, index = d.getNextStringValue()
// 	obj.History = append(obj.History, index)
// 	obj.Prop7 = Primitive{Type: "string", Value: value}

// 	return obj, nil
// }

// func decodeTimeTableTypeGDTO(d *Decoder) (Primitive, error) {
// 	value, index := d.getNextValue(0)
// 	parentObj := Primitive{Type: "nl.eveoh.mytimetable.web.gwt.shared.gdto.TimetableTypeGDTO", History: []int{index}}
// 	obj := TimetableTypeGDTO{History: []int{}}

// 	dataType, index := d.getNextStringValue()
// 	obj.History = append(obj.History, index)
// 	value, index = d.getNextValue(0)
// 	obj.History = append(obj.History, index)
// 	obj.ChildEventSequenceFilterMode = Primitive{Type: dataType, Value: value}

// 	dataType, index = d.getNextStringValue()
// 	obj.History = append(obj.History, index)
// 	value, index = d.getNextValue(0)
// 	obj.History = append(obj.History, index)
// 	obj.ChildOptionMode = Primitive{Type: dataType, Value: value}

// 	dataType, index = d.getNextStringValue()
// 	obj.History = append(obj.History, index)
// 	value, index = d.getNextValue(0)
// 	obj.History = append(obj.History, index)
// 	obj.SequenceFilterMode = Primitive{Type: dataType, Value: value}

// 	dataType, index = d.getNextStringValue()
// 	obj.History = append(obj.History, index)
// 	value, index = d.getNextValue(0)
// 	obj.History = append(obj.History, index)
// 	obj.EventTypeGroupMode = Primitive{Type: dataType, Value: value}

// 	value, index = d.getNextStringValue()
// 	obj.History = append(obj.History, index)
// 	obj.Prop1 = Primitive{Type: "string", Value: value}

// 	value, index = d.getNextStringValue()
// 	obj.History = append(obj.History, index)
// 	obj.Prop2 = Primitive{Type: "string", Value: value}

// 	value, index = d.getNextStringValue()
// 	obj.History = append(obj.History, index)
// 	obj.Prop3 = Primitive{Type: "string", Value: value}

// 	dataType, index = d.getNextStringValue()
// 	obj.History = append(obj.History, index)
// 	value, index = d.getNextValue(0)
// 	obj.History = append(obj.History, index)
// 	obj.OptionMode = Primitive{Type: dataType, Value: value}

// 	value, index = d.getNextValue(false)
// 	obj.History = append(obj.History, index)
// 	obj.Prop4 = Primitive{Type: "boolean", Value: value}

// 	value, index = d.getNextValue(false)
// 	obj.History = append(obj.History, index)
// 	obj.Prop5 = Primitive{Type: "boolean", Value: value}

// 	value, index = d.getNextStringValue()
// 	obj.History = append(obj.History, index)
// 	obj.Prop6 = Primitive{Type: "object", Value: value}

// 	dataType, index = d.getNextStringValue()
// 	obj.History = append(obj.History, index)
// 	value, index = d.getNextValue(0)
// 	obj.History = append(obj.History, index)
// 	obj.SearchMatchMode = Primitive{Type: dataType, Value: value}

// 	value, index = d.getNextValue(0)
// 	obj.History = append(obj.History, index)
// 	obj.Prop7 = Primitive{Type: "int", Value: value}

// 	value, index = d.getNextValue(false)
// 	obj.History = append(obj.History, index)
// 	obj.Prop8 = Primitive{Type: "boolean", Value: value}

// 	value, index = d.getNextValue(false)
// 	obj.History = append(obj.History, index)
// 	obj.Prop9 = Primitive{Type: "boolean", Value: value}

// 	value, index = d.getNextValue(false)
// 	obj.History = append(obj.History, index)
// 	obj.Prop10 = Primitive{Type: "boolean", Value: value}

// 	// decode linkedHashSet
// 	dataType, index = d.getNextStringValue()
// 	obj.History = append(obj.History, index)
// 	size, index := d.getNextValue(0)
// 	obj.History = append(obj.History, index)
// 	println("Decoding LinkedHashSet for prop11 with size:", size)
// 	obj.Prop11 = Primitive{Type: dataType, Value: LinkedHashSet{Elements: make([]Primitive, 0, size.(int))}}

// 	value, index = d.getNextValue(0)
// 	obj.History = append(obj.History, index)
// 	obj.Prop12 = Primitive{Type: "int", Value: value}

// 	parentObj.Value = obj
// 	return parentObj, nil
// }

// func (d *Decoder) getNextStringValue() (string, int) {
// 	value := d.indices[d.cursor]
// 	d.cursor--
// 	if value == 0 {
// 		return "null", value
// 	}
// 	if value < 0 {
// 		log.Fatalf("negative index encountered in getNextStringValue")
// 	}
// 	return d.strings[value-1], value
// }

// func (d *Decoder) getNextValue(defaultValue any) (any, int) {
// 	value := d.indices[d.cursor]
// 	d.cursor--
// 	if value == 0 {
// 		return defaultValue, value
// 	}
// 	return value, value
// }

func (d *Decoder) readValue() int {
	value := d.indices[d.cursor]
	d.cursor--
	return value
}

func pop(slice *[]interface{}) (interface{}, error) {
	if len(*slice) == 0 {
		return nil, fmt.Errorf("slice is empty")
	}
	lastIndex := len(*slice) - 1
	val := (*slice)[lastIndex]
	*slice = (*slice)[:lastIndex]
	return val, nil
}
