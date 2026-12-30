package checks

import "time"

// Severity ranks finding impact.
type Severity string

const (
	SeverityCritical Severity = "critical"
	SeverityHigh     Severity = "high"
	SeverityMedium   Severity = "medium"
	SeverityLow      Severity = "low"
	SeverityInfo     Severity = "info"
)

func severityRank(s Severity) int {
	switch s {
	case SeverityCritical:
		return 0
	case SeverityHigh:
		return 1
	case SeverityMedium:
		return 2
	case SeverityLow:
		return 3
	default:
		return 4
	}
}

// Finding represents a single rule violation or diagnostic.
type Finding struct {
	RuleID   string   `json:"rule_id"`
	Severity Severity `json:"severity"`
	Tool     string   `json:"tool,omitempty"`
	Message  string   `json:"message"`
	Hint     string   `json:"hint,omitempty"`
}

// Blocks reports whether the finding reaches the exit threshold (high by default).
func (f Finding) Blocks(failOn Severity) bool {
	if failOn == "" {
		failOn = SeverityHigh
	}
	return f.Severity != SeverityInfo && severityRank(f.Severity) <= severityRank(failOn)
}

// ToolTokenUsage tracks estimated token size for one tool definition.
type ToolTokenUsage struct {
	Name   string `json:"name"`
	Tokens int    `json:"tokens"`
	Chars  int    `json:"chars"`
}

// Report is the complete output of a check run.
type Report struct {
	Transport       string           `json:"transport"`
	Target          string           `json:"target,omitempty"`
	ServerName      string           `json:"server_name,omitempty"`
	ServerVersion   string           `json:"server_version,omitempty"`
	ProtocolVersion string           `json:"protocol_version,omitempty"`
	Command         []string         `json:"command,omitempty"`
	DurationMs      int64            `json:"duration_ms"`
	ToolCount       int              `json:"tool_count"`
	ResourceCount   int              `json:"resource_count,omitempty"`
	PromptCount     int              `json:"prompt_count,omitempty"`
	TotalTokens     int              `json:"total_tokens"`
	ToolTokens      []ToolTokenUsage `json:"tool_tokens,omitempty"`
	Findings        []Finding        `json:"findings"`
	FailOn          Severity         `json:"-"`
	Passed          bool             `json:"passed"`
}

// Options configures a check run.
type Options struct {
	Command         []string
	URL             string
	Headers         map[string]string
	ProtocolVersion string
	IgnoreRules     []string
	FailOn          Severity
	Timeout         time.Duration
	MaxTokens       int
	ToolMaxTokens   int
	// ToolDescriptionMaxChars is the per-tool description limit for MCP018 (default 500).
	ToolDescriptionMaxChars int
	Fuzz                    bool
	FuzzTools               []string
	FuzzUnsafe              bool
}
