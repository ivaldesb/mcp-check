package checks

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/ivaldesb/mcp-check/internal/protocol"
)

// DefaultMaxDescriptionChars is the default character limit for a single tool description (MCP018).
const DefaultMaxDescriptionChars = 500

var validToolNameRe = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,64}$`)

var validJSONTypes = map[string]bool{
	"string":  true,
	"number":  true,
	"integer": true,
	"boolean": true,
	"object":  true,
	"array":   true,
	"null":    true,
}

var disallowedTopLevelCombinators = []string{"oneOf", "anyOf", "allOf", "not"}

// CheckSchemas validates tool names, descriptions, and inputSchema compatibility.
// Descriptions longer than maxDescriptionChars raise MCP018; zero uses DefaultMaxDescriptionChars.
func CheckSchemas(tools []protocol.Tool, maxDescriptionChars int) []Finding {
	if maxDescriptionChars <= 0 {
		maxDescriptionChars = DefaultMaxDescriptionChars
	}
	var findings []Finding
	seen := make(map[string]bool, len(tools))

	for _, tool := range tools {
		name := tool.Name

		if seen[name] {
			findings = append(findings, Finding{
				RuleID:   "MCP010",
				Severity: SeverityCritical,
				Tool:     name,
				Message:  fmt.Sprintf("duplicate tool name %q", name),
				Hint:     "Every tool exposed by tools/list must have a unique name.",
			})
		}
		seen[name] = true

		if !validToolNameRe.MatchString(name) {
			findings = append(findings, Finding{
				RuleID:   "MCP013",
				Severity: SeverityHigh,
				Tool:     name,
				Message:  fmt.Sprintf("invalid tool name %q (must match ^[a-zA-Z0-9_-]{1,64}$)", name),
				Hint:     "Use only ASCII letters, digits, underscores, and hyphens (max 64 characters).",
			})
		}

		desc := strings.TrimSpace(tool.Description)
		if len(desc) < 10 {
			findings = append(findings, Finding{
				RuleID:   "MCP012",
				Severity: SeverityLow,
				Tool:     name,
				Message:  "tool description is empty or too terse (<10 chars)",
				Hint:     "Add a clear description explaining when and how the model should call this tool.",
			})
		}

		if n := utf8.RuneCountInString(desc); n > maxDescriptionChars {
			findings = append(findings, Finding{
				RuleID:   "MCP018",
				Severity: SeverityLow,
				Tool:     name,
				Message:  fmt.Sprintf("tool description is too long (%d characters, limit %d)", n, maxDescriptionChars),
				Hint:     "Shorten the description to what the model needs; long descriptions consume context tokens on every request.",
			})
		}

		if tool.InputSchema == nil {
			findings = append(findings, Finding{
				RuleID:   "MCP010",
				Severity: SeverityHigh,
				Tool:     name,
				Message:  "missing inputSchema",
				Hint:     "Provide an inputSchema object with \"type\": \"object\" and \"properties\".",
			})
			continue
		}

		schema := tool.InputSchema
		schemaType, _ := schema["type"].(string)
		if schemaType != "object" {
			findings = append(findings, Finding{
				RuleID:   "MCP010",
				Severity: SeverityHigh,
				Tool:     name,
				Message:  fmt.Sprintf("inputSchema.type must be \"object\", got %q", schemaType),
				Hint:     "MCP tool inputSchema root must always be a JSON Schema object.",
			})
		}

		for _, comb := range disallowedTopLevelCombinators {
			if _, ok := schema[comb]; ok {
				findings = append(findings, Finding{
					RuleID:   "MCP011",
					Severity: SeverityMedium,
					Tool:     name,
					Message:  fmt.Sprintf("top-level %q in inputSchema is rejected by strict LLM clients", comb),
					Hint:     "Flatten top-level schema combinators into object properties.",
				})
			}
		}

		if ref, ok := schema["$ref"]; ok {
			findings = append(findings, Finding{
				RuleID:   "MCP011",
				Severity: SeverityMedium,
				Tool:     name,
				Message:  fmt.Sprintf("unresolved top-level $ref %v in inputSchema", ref),
				Hint:     "Inline JSON Schema references before exposing tool schemas.",
			})
		}

		props, _ := schema["properties"].(map[string]any)
		propNames := make([]string, 0, len(props))
		for propName := range props {
			propNames = append(propNames, propName)
		}
		sort.Strings(propNames)

		for _, propName := range propNames {
			propVal := props[propName]
			propMap, ok := propVal.(map[string]any)
			if !ok {
				findings = append(findings, Finding{
					RuleID:   "MCP011",
					Severity: SeverityMedium,
					Tool:     name,
					Message:  fmt.Sprintf("property %q definition is not an object", propName),
					Hint:     "Define each property as a JSON Schema object with type and description.",
				})
				continue
			}

			if ref, hasRef := propMap["$ref"]; hasRef {
				findings = append(findings, Finding{
					RuleID:   "MCP011",
					Severity: SeverityMedium,
					Tool:     name,
					Message:  fmt.Sprintf("unresolved $ref %v on property %q", ref, propName),
					Hint:     "Inline JSON Schema references before exposing tool schemas.",
				})
			} else if !hasValidPropertyType(propMap) {
				findings = append(findings, Finding{
					RuleID:   "MCP011",
					Severity: SeverityMedium,
					Tool:     name,
					Message:  fmt.Sprintf("property %q has missing or invalid type %v", propName, propMap["type"]),
					Hint:     "Set type to one of: string, number, integer, boolean, object, array, null.",
				})
			} else if isArrayProperty(propMap) {
				if items, ok := propMap["items"].(map[string]any); !ok || items == nil {
					findings = append(findings, Finding{
						RuleID:   "MCP016",
						Severity: SeverityHigh,
						Tool:     name,
						Message:  fmt.Sprintf("property %q has type \"array\" without a valid \"items\" schema", propName),
						Hint:     "Define an \"items\" object schema (e.g. {\"type\": \"string\"}) for every array property.",
					})
				}
			}

			if pDesc, ok := propMap["description"].(string); !ok || strings.TrimSpace(pDesc) == "" {
				findings = append(findings, Finding{
					RuleID:   "MCP012",
					Severity: SeverityLow,
					Tool:     name,
					Message:  fmt.Sprintf("property %q is missing a description", propName),
					Hint:     "Describe each parameter to improve LLM tool-calling accuracy.",
				})
			}
		}

		if reqRaw, ok := schema["required"].([]any); ok {
			for _, item := range reqRaw {
				reqKey, ok := item.(string)
				if !ok {
					continue
				}
				if _, exists := props[reqKey]; !exists {
					findings = append(findings, Finding{
						RuleID:   "MCP010",
						Severity: SeverityHigh,
						Tool:     name,
						Message:  fmt.Sprintf("required key %q is not declared in inputSchema.properties", reqKey),
						Hint:     "Declare every required parameter inside properties or remove it from required.",
					})
				}
			}
		}
	}

	return findings
}

func hasValidPropertyType(propMap map[string]any) bool {
	if rawType, ok := propMap["type"]; ok {
		switch t := rawType.(type) {
		case string:
			return validJSONTypes[t]
		case []any:
			if len(t) == 0 {
				return false
			}
			for _, item := range t {
				s, ok := item.(string)
				if !ok || !validJSONTypes[s] {
					return false
				}
			}
			return true
		default:
			return false
		}
	}
	for _, key := range []string{"enum", "const", "anyOf", "oneOf"} {
		if _, ok := propMap[key]; ok {
			return true
		}
	}
	return false
}

func isArrayProperty(propMap map[string]any) bool {
	rawType, ok := propMap["type"]
	if !ok {
		return false
	}
	switch t := rawType.(type) {
	case string:
		return t == "array"
	case []any:
		for _, item := range t {
			if s, ok := item.(string); ok && s == "array" {
				return true
			}
		}
	}
	return false
}
