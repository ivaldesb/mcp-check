package report

import (
	"bytes"
	"encoding/xml"
	"errors"
	"strconv"
	"strings"
	"testing"

	"github.com/ivaldesb/mcp-check/internal/checks"
)

func TestFormatJUnitCountsAndOutcome(t *testing.T) {
	for _, tt := range []struct {
		name       string
		severities []checks.Severity
		failOn     checks.Severity
		passed     bool
		failures   int
	}{
		{"clean", nil, "", true, 0},
		{"default threshold", []checks.Severity{checks.SeverityCritical, checks.SeverityHigh, checks.SeverityMedium, checks.SeverityLow, checks.SeverityInfo}, "", false, 2},
		{"below default threshold", []checks.Severity{checks.SeverityMedium, checks.SeverityLow, checks.SeverityInfo}, "", true, 0},
		{"high passes at critical threshold", []checks.Severity{checks.SeverityHigh}, checks.SeverityCritical, true, 0},
		{"medium fails at medium threshold", []checks.Severity{checks.SeverityMedium}, checks.SeverityMedium, false, 1},
		{"low fails but info passes", []checks.Severity{checks.SeverityLow, checks.SeverityInfo}, checks.SeverityLow, false, 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := &checks.Report{FailOn: tt.failOn, Passed: tt.passed}
			for _, s := range tt.severities {
				r.Findings = append(r.Findings, checks.Finding{RuleID: "MCP012", Severity: s, Tool: string(s), Message: string(s)})
			}
			var buf bytes.Buffer
			if err := FormatJUnit(&buf, r); err != nil {
				t.Fatal(err)
			}
			var suite struct {
				XMLName  xml.Name `xml:"testsuite"`
				Tests    string   `xml:"tests,attr"`
				Failures string   `xml:"failures,attr"`
				Cases    []struct {
					Failure *struct{} `xml:"failure"`
					Output  string    `xml:"system-out"`
				} `xml:"testcase"`
			}
			if err := xml.Unmarshal(buf.Bytes(), &suite); err != nil {
				t.Fatal(err)
			}
			if suite.Tests != strconv.Itoa(len(r.Findings)) || len(suite.Cases) != len(r.Findings) {
				t.Fatalf("tests=%q with %d testcases for %d findings", suite.Tests, len(suite.Cases), len(r.Findings))
			}
			failures := 0
			for i, c := range suite.Cases {
				if c.Failure != nil {
					failures++
				} else if !strings.Contains(c.Output, r.Findings[i].Message) {
					t.Errorf("testcase %d lost its diagnostic in system-out", i)
				}
				// Fixtures list findings from highest to lowest severity, as the runner does.
				if (c.Failure != nil) != (i < tt.failures) {
					t.Errorf("testcase %d has wrong outcome for %s", i, r.Findings[i].Severity)
				}
			}
			if (failures == 0) != r.Passed {
				t.Errorf("%d failures inconsistent with Passed=%v", failures, r.Passed)
			}
			if suite.Failures != strconv.Itoa(tt.failures) || failures != tt.failures {
				t.Errorf("failures=%q with %d failed testcases, want %d", suite.Failures, failures, tt.failures)
			}
		})
	}
}

func TestFormatJUnitEscapesFailureDetails(t *testing.T) {
	message := `expected <result> & got "error"`
	tool := `search <a> & "b"`
	hint := `use 'x' & <y>`
	r := &checks.Report{Findings: []checks.Finding{{RuleID: "MCP002", Severity: checks.SeverityCritical, Tool: tool, Message: message, Hint: hint}}}
	var buf bytes.Buffer
	if err := FormatJUnit(&buf, r); err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(buf.String(), "</testsuite>\n") {
		t.Error("expected exactly one LF after </testsuite>")
	}
	var suite struct {
		Case struct {
			Name    string `xml:"name,attr"`
			Failure struct {
				Message string `xml:"message,attr"`
				Text    string `xml:",chardata"`
			} `xml:"failure"`
		} `xml:"testcase"`
	}
	if err := xml.Unmarshal(buf.Bytes(), &suite); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(suite.Case.Name, tool) || suite.Case.Failure.Message != message || !strings.Contains(suite.Case.Failure.Text, hint) {
		t.Errorf("diagnostic changed after XML decoding: %+v", suite.Case)
	}
}

type junitErrorWriter struct{ err error }

func (w junitErrorWriter) Write([]byte) (int, error) { return 0, w.err }

func TestFormatJUnitReturnsWriterError(t *testing.T) {
	want := errors.New("report write failed")
	if err := FormatJUnit(junitErrorWriter{want}, &checks.Report{Passed: true}); !errors.Is(err, want) {
		t.Fatalf("FormatJUnit returned %v, want %v", err, want)
	}
}
