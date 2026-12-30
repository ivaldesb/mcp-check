package report

import (
	"encoding/xml"
	"io"

	"github.com/ivaldesb/mcp-check/internal/checks"
)

type junitSuite struct {
	XMLName  xml.Name    `xml:"testsuite"`
	Name     string      `xml:"name,attr"`
	Tests    int         `xml:"tests,attr"`
	Failures int         `xml:"failures,attr"`
	Time     float64     `xml:"time,attr"`
	Cases    []junitCase `xml:"testcase"`
}

type junitCase struct {
	Name      string        `xml:"name,attr"`
	Classname string        `xml:"classname,attr"`
	Failure   *junitFailure `xml:"failure,omitempty"`
	Output    string        `xml:"system-out,omitempty"`
}

type junitFailure struct {
	Message string `xml:"message,attr"`
	Text    string `xml:",chardata"`
}

// FormatJUnit writes one JUnit testcase per finding, using the run's exit threshold.
func FormatJUnit(w io.Writer, r *checks.Report) error {
	suite := junitSuite{
		Name:  "mcp-check",
		Tests: len(r.Findings),
		Time:  float64(r.DurationMs) / 1000,
		Cases: make([]junitCase, 0, len(r.Findings)),
	}
	for _, f := range r.Findings {
		name := f.RuleID
		if f.Tool != "" {
			name += " [" + f.Tool + "]"
		}
		c := junitCase{Name: name, Classname: "mcp-check"}
		details := string(f.Severity) + ": " + f.Message
		if f.Hint != "" {
			details += "\nHint: " + f.Hint
		}
		if f.Blocks(r.FailOn) {
			suite.Failures++
			c.Failure = &junitFailure{Message: f.Message, Text: details}
		} else {
			c.Output = details
		}
		suite.Cases = append(suite.Cases, c)
	}

	if _, err := io.WriteString(w, xml.Header); err != nil {
		return err
	}
	enc := xml.NewEncoder(w)
	enc.Indent("", "  ")
	if err := enc.Encode(suite); err != nil {
		return err
	}
	_, err := io.WriteString(w, "\n")
	return err
}
