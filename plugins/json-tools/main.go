// Command json-tools exposes deterministic JSON helpers to Vilox actions.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"reflect"
	"sort"
	"strings"
)

type difference struct {
	Path         string `json:"path"`
	Left         any    `json:"left"`
	Right        any    `json:"right"`
	LeftMissing  bool   `json:"leftMissing,omitempty"`
	RightMissing bool   `json:"rightMissing,omitempty"`
}

func main() {
	if len(os.Args) != 2 {
		fail("usage: json-tools <merge-patch|diff>")
	}
	switch os.Args[1] {
	case "merge-patch":
		runMergePatch()
	case "diff":
		runDiff()
	default:
		fail("unknown command: " + os.Args[1])
	}
}

func runMergePatch() {
	input, err := readObject()
	if err != nil {
		fail(err.Error())
	}
	document, ok := input["document"]
	if !ok {
		fail("document is required")
	}
	patch, ok := input["patch"].(map[string]any)
	if !ok {
		fail("patch must be an object")
	}
	writeObject(map[string]any{"result": applyMergePatch(document, patch)})
}

func applyMergePatch(document any, patch map[string]any) any {
	target, ok := document.(map[string]any)
	if !ok {
		target = map[string]any{}
	}
	result := make(map[string]any, len(target)+len(patch))
	for key, value := range target {
		result[key] = value
	}
	for key, value := range patch {
		if value == nil {
			delete(result, key)
			continue
		}
		if child, ok := value.(map[string]any); ok {
			result[key] = applyMergePatch(result[key], child)
			continue
		}
		result[key] = value
	}
	return result
}

func runDiff() {
	input, err := readObject()
	if err != nil {
		fail(err.Error())
	}
	left, leftOK := input["left"]
	right, rightOK := input["right"]
	if !leftOK || !rightOK {
		fail("left and right are required")
	}
	differences := make([]difference, 0)
	collectDiff(left, right, "", &differences)
	writeObject(map[string]any{
		"equal":       len(differences) == 0,
		"differences": differences,
	})
}

func collectDiff(left, right any, path string, differences *[]difference) {
	if leftObject, ok := left.(map[string]any); ok {
		if rightObject, ok := right.(map[string]any); ok {
			keys := make(map[string]bool, len(leftObject)+len(rightObject))
			for key := range leftObject {
				keys[key] = true
			}
			for key := range rightObject {
				keys[key] = true
			}
			ordered := make([]string, 0, len(keys))
			for key := range keys {
				ordered = append(ordered, key)
			}
			sort.Strings(ordered)
			for _, key := range ordered {
				leftValue, leftPresent := leftObject[key]
				rightValue, rightPresent := rightObject[key]
				child := path + "/" + escapePointer(key)
				switch {
				case !leftPresent:
					*differences = append(*differences, difference{
						Path: child, Right: rightValue, LeftMissing: true,
					})
				case !rightPresent:
					*differences = append(*differences, difference{
						Path: child, Left: leftValue, RightMissing: true,
					})
				default:
					collectDiff(leftValue, rightValue, child, differences)
				}
			}
			return
		}
	}
	if leftArray, ok := left.([]any); ok {
		if rightArray, ok := right.([]any); ok {
			size := len(leftArray)
			if len(rightArray) > size {
				size = len(rightArray)
			}
			for index := 0; index < size; index++ {
				child := fmt.Sprintf("%s/%d", path, index)
				switch {
				case index >= len(leftArray):
					*differences = append(*differences, difference{
						Path: child, Right: rightArray[index], LeftMissing: true,
					})
				case index >= len(rightArray):
					*differences = append(*differences, difference{
						Path: child, Left: leftArray[index], RightMissing: true,
					})
				default:
					collectDiff(leftArray[index], rightArray[index], child, differences)
				}
			}
			return
		}
	}
	if !reflect.DeepEqual(left, right) {
		*differences = append(*differences, difference{
			Path: path, Left: left, Right: right,
		})
	}
}

func escapePointer(key string) string {
	return strings.ReplaceAll(strings.ReplaceAll(key, "~", "~0"), "/", "~1")
}

func readObject() (map[string]any, error) {
	decoder := json.NewDecoder(os.Stdin)
	decoder.UseNumber()
	var input map[string]any
	if err := decoder.Decode(&input); err != nil {
		return nil, fmt.Errorf("invalid JSON input: %w", err)
	}
	if input == nil {
		return nil, errors.New("input must be a JSON object")
	}
	if err := decoder.Decode(new(any)); !errors.Is(err, io.EOF) {
		return nil, errors.New("input must contain exactly one JSON object")
	}
	return input, nil
}

func writeObject(value map[string]any) {
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		fail(err.Error())
	}
}

func fail(message string) {
	fmt.Fprintln(os.Stderr, message)
	os.Exit(1)
}
