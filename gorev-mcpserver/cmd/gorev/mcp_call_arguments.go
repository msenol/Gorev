package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	mcpgo "github.com/mark3labs/mcp-go/mcp"
	"github.com/msenol/gorev/internal/i18n"
	"github.com/msenol/gorev/internal/mcp"
)

// toolNamed gives the tool the server registers under the name. A tool the server
// does not register is refused here, before anything is opened
func toolNamed(name string) (*mcpgo.Tool, error) {
	tools := mcp.ListTools()
	for i := range tools {
		if tools[i].Name == name {
			return &tools[i], nil
		}
	}
	return nil, errors.New(i18n.T("error.unknownTool", map[string]interface{}{"Tool": name}))
}

// argumentsOf gives the parameters of a call from the arguments which follow the
// name of the tool. One argument which is a JSON object holds every parameter of
// its own; otherwise every argument is name=value, and the schema of the tool says
// of which type each value is
func argumentsOf(tool *mcpgo.Tool, args []string) (map[string]interface{}, error) {
	if len(args) == 1 {
		var object map[string]interface{}
		if err := json.Unmarshal([]byte(args[0]), &object); err == nil && object != nil {
			return object, nil
		}
	}

	params := make(map[string]interface{}, len(args))
	for _, arg := range args {
		name, value, found := strings.Cut(arg, "=")
		if !found || name == "" {
			return nil, errors.New(i18n.T("error.argumentNotNameValue",
				map[string]interface{}{"Argument": arg}))
		}
		parsed, err := valueOf(tool, name, value)
		if err != nil {
			return nil, err
		}
		params[name] = parsed
	}
	return params, nil
}

// valueOf gives the value of a parameter from the text which follows name=.
// The schema of the tool says which type the value takes: an object or an array
// is JSON of that kind, a boolean is true or false and a number is written as
// JSON writes it; a text stays as it is written, whatever it looks like. A name
// the schema does not declare, as an alias a handler reads, takes true, false
// and JSON
func valueOf(tool *mcpgo.Tool, name, value string) (interface{}, error) {
	property, _ := tool.InputSchema.Properties[name].(map[string]interface{})
	kind, _ := property["type"].(string)
	switch kind {
	case "object", "array":
		return jsonOfKind(name, kind, value)
	case "boolean":
		if value == "true" {
			return true, nil
		}
		if value == "false" {
			return false, nil
		}
		return nil, errors.New(i18n.T("error.valueNotBoolean",
			map[string]interface{}{"Name": name, "Value": value}))
	case "number":
		var decoded interface{}
		if err := json.Unmarshal([]byte(value), &decoded); err == nil {
			if number, ok := decoded.(float64); ok {
				return number, nil
			}
		}
		return nil, errors.New(i18n.T("error.valueNotNumber",
			map[string]interface{}{"Name": name, "Value": value}))
	case "string":
		return value, nil
	}

	switch value {
	case "true":
		return true, nil
	case "false":
		return false, nil
	}
	if strings.HasPrefix(value, "{") || strings.HasPrefix(value, "[") {
		var decoded interface{}
		if err := json.Unmarshal([]byte(value), &decoded); err == nil {
			return decoded, nil
		}
	}
	return value, nil
}

// jsonOfKind gives the object or the array which a text holds in JSON. A text
// which is not JSON of that kind fails with the message which names the
// parameter; the error of the decoder stays reachable as the cause
func jsonOfKind(name, kind, value string) (interface{}, error) {
	key := "error.valueNotObject"
	if kind == "array" {
		key = "error.valueNotArray"
	}
	message := i18n.T(key, map[string]interface{}{"Name": name})

	var decoded interface{}
	if err := json.Unmarshal([]byte(value), &decoded); err != nil {
		return nil, fmt.Errorf("%s: %w", message, err)
	}
	_, isObject := decoded.(map[string]interface{})
	_, isArray := decoded.([]interface{})
	if (kind == "object" && isObject) || (kind == "array" && isArray) {
		return decoded, nil
	}
	return nil, errors.New(message)
}
