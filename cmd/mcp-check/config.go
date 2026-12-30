package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

const defaultConfigFile = ".mcpcheck.json"

type fileConfig struct {
	ProtocolVersion         *string  `json:"protocol_version,omitempty"`
	Timeout                 *string  `json:"timeout,omitempty"`
	MaxTokens               *int     `json:"max_tokens,omitempty"`
	ToolMaxTokens           *int     `json:"tool_max_tokens,omitempty"`
	ToolDescriptionMaxChars *int     `json:"tool_description_max_chars,omitempty"`
	Format                  *string  `json:"format,omitempty"`
	Lang                    *string  `json:"lang,omitempty"`
	Quiet                   *bool    `json:"quiet,omitempty"`
	FailOn                  *string  `json:"fail_on,omitempty"`
	IgnoreRules             []string `json:"ignore_rules,omitempty"`
	Fuzz                    *bool    `json:"fuzz,omitempty"`
	FuzzTools               []string `json:"fuzz_tools,omitempty"`
	FuzzUnsafe              *bool    `json:"fuzz_unsafe,omitempty"`
	Output                  *string  `json:"output,omitempty"`
}

func loadFileConfig(explicitPath string) (*fileConfig, error) {
	path := strings.TrimSpace(explicitPath)
	explicit := path != ""
	if !explicit {
		path = defaultConfigFile
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if !explicit && errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("reading config %s: %w", path, err)
	}

	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()

	var cfg fileConfig
	if err := dec.Decode(&cfg); err != nil {
		return nil, fmt.Errorf("parsing config %s: %w", path, err)
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return nil, fmt.Errorf("parsing config %s: unexpected trailing data", path)
	}
	return &cfg, nil
}
