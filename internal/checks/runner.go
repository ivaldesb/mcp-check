package checks

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/ivaldesb/mcp-check/internal/protocol"
)

// Run executes all configured checks against the target MCP stdio server.
func Run(ctx context.Context, opts Options) (*Report, error) {
	if opts.Timeout <= 0 {
		opts.Timeout = 10 * time.Second
	}
	if opts.MaxTokens <= 0 {
		opts.MaxTokens = 4000
	}
	if opts.ToolMaxTokens <= 0 {
		opts.ToolMaxTokens = 800
	}
	if opts.ToolDescriptionMaxChars <= 0 {
		opts.ToolDescriptionMaxChars = DefaultMaxDescriptionChars
	}

	start := time.Now()
	report := &Report{
		FailOn:   opts.FailOn,
		Command:  opts.Command,
		Findings: []Finding{},
	}

	var (
		client protocol.Client
		err    error
	)
	if opts.URL != "" {
		report.Transport = "http"
		report.Target = opts.URL
		client, err = protocol.StartHTTP(opts.URL, opts.Headers)
	} else {
		report.Transport = "stdio"
		client, err = protocol.Start(ctx, opts.Command)
	}
	if err != nil {
		return nil, err
	}

	initRes, initFindings := checkInitialize(ctx, client, opts.Timeout, opts.ProtocolVersion)
	report.Findings = append(report.Findings, initFindings...)
	if initRes != nil {
		report.ServerName = initRes.ServerInfo.Name
		report.ServerVersion = initRes.ServerInfo.Version
		report.ProtocolVersion = initRes.ProtocolVersion
	}

	if initRes != nil && !hasCritical(initFindings) {
		_ = client.Notify("notifications/initialized", map[string]any{})

		tools, listFindings := checkToolsList(ctx, client, opts.Timeout)
		report.Findings = append(report.Findings, listFindings...)
		report.ToolCount = len(tools)

		if !hasCritical(listFindings) {
			report.Findings = append(report.Findings, CheckSchemas(tools, opts.ToolDescriptionMaxChars)...)
			totalTok, tokUsage, tokFindings := CheckTokens(tools, opts.MaxTokens, opts.ToolMaxTokens)
			report.TotalTokens = totalTok
			report.ToolTokens = tokUsage
			report.Findings = append(report.Findings, tokFindings...)
		}

		var (
			resources []protocol.Resource
			prompts   []protocol.Prompt
		)
		if initRes.Capabilities != nil {
			if _, ok := initRes.Capabilities["resources"]; ok && client.Alive() {
				var resFindings []Finding
				resources, resFindings = checkResourcesList(ctx, client, opts.Timeout)
				report.ResourceCount = len(resources)
				report.Findings = append(report.Findings, resFindings...)
			}
			if _, ok := initRes.Capabilities["prompts"]; ok && client.Alive() {
				var promptFindings []Finding
				prompts, promptFindings = checkPromptsList(ctx, client, opts.Timeout)
				report.PromptCount = len(prompts)
				report.Findings = append(report.Findings, promptFindings...)
			}
		}

		report.Findings = append(report.Findings, CheckSecurity(tools, resources, prompts)...)

		if !hasCritical(listFindings) && opts.Fuzz && len(tools) > 0 && client.Alive() {
			report.Findings = append(report.Findings, CheckFuzz(ctx, client, tools, opts.Timeout, opts.FuzzTools, opts.FuzzUnsafe)...)
		}
	}

	cleanExit, _ := client.Close(2 * time.Second)
	if client.Transport() == "stdio" {
		report.Findings = append(report.Findings, checkPollutedStdout(client.PollutedStdout())...)
		report.Findings = append(report.Findings, checkCleanExit(cleanExit)...)
	}

	if len(opts.IgnoreRules) > 0 {
		ignored := make(map[string]bool, len(opts.IgnoreRules))
		for _, id := range opts.IgnoreRules {
			if norm := strings.ToUpper(strings.TrimSpace(id)); norm != "" {
				ignored[norm] = true
			}
		}
		filtered := make([]Finding, 0, len(report.Findings))
		for _, f := range report.Findings {
			if !ignored[strings.ToUpper(f.RuleID)] {
				filtered = append(filtered, f)
			}
		}
		report.Findings = filtered
	}

	sort.SliceStable(report.Findings, func(i, j int) bool {
		return severityRank(report.Findings[i].Severity) < severityRank(report.Findings[j].Severity)
	})

	report.DurationMs = time.Since(start).Milliseconds()
	report.Passed = !hasBlocking(report.Findings, report.FailOn)
	return report, nil
}

func hasCritical(findings []Finding) bool {
	for _, f := range findings {
		if f.Severity == SeverityCritical {
			return true
		}
	}
	return false
}

func hasBlocking(findings []Finding, failOn Severity) bool {
	for _, f := range findings {
		if f.Blocks(failOn) {
			return true
		}
	}
	return false
}
