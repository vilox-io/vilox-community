// Command json-tools exposes deterministic JSON helpers to Vilox actions.
package main

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"sort"
	"strings"

	"github.com/vilox-io/vilox/sdk/plugin"
)

type difference struct {
	Path         string `json:"path"`
	Left         any    `json:"left"`
	Right        any    `json:"right"`
	LeftMissing  bool   `json:"leftMissing,omitempty"`
	RightMissing bool   `json:"rightMissing,omitempty"`
}

func main() {
	plugin.Commands{"merge-patch": runMergePatch, "diff": runDiff}.Main()
}

func runMergePatch(_ context.Context, input plugin.Object) (plugin.Object, error) {
	document, ok := input["document"]
	if !ok {
		return nil, errors.New("document is required")
	}
	patch, ok := input["patch"].(map[string]any)
	if !ok {
		return nil, errors.New("patch must be an object")
	}
	return plugin.Object{"result": applyMergePatch(document, patch)}, nil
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

func runDiff(_ context.Context, input plugin.Object) (plugin.Object, error) {
	left, leftOK := input["left"]
	right, rightOK := input["right"]
	if !leftOK || !rightOK {
		return nil, errors.New("left and right are required")
	}
	differences := make([]difference, 0)
	collectDiff(left, right, "", &differences)
	return plugin.Object{
		"equal":       len(differences) == 0,
		"differences": differences,
	}, nil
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
