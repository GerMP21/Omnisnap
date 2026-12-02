package schema

import (
	"encoding/json"
	"fmt"
	"io"
)

// Config is a project's omnisnap.config.json (config/1.json): the job
// file's settings without pages and output, read from the working directory
// (SPEC-cli.md, "Config file"). Flags and the job file win over it; it wins
// over the defaults.
type Config struct {
	Schema     string     `json:"$schema,omitempty"`
	Engines    []string   `json:"engines,omitempty"`
	Baseline   string     `json:"baseline,omitempty"`
	Viewport   *Viewport  `json:"viewport,omitempty"`
	Viewports  []Viewport `json:"viewports,omitempty"`
	Runs       *int       `json:"runs,omitempty"`
	Probes     *bool      `json:"probes,omitempty"`
	FontParity *bool      `json:"fontParity,omitempty"`
	Neutral    *bool      `json:"neutral,omitempty"`
	Timeouts   *Timeouts  `json:"timeouts,omitempty"`
	HostID     string     `json:"hostId,omitempty"`
}

// DecodeConfig reads a config file strictly: an unknown field, pages or
// output is an error that names the field.
func DecodeConfig(r io.Reader) (*Config, error) {
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()
	var c Config
	if err := dec.Decode(&c); err != nil {
		return nil, fmt.Errorf("schema: config: %w", err)
	}
	if dec.More() {
		return nil, fmt.Errorf("schema: config: more than one JSON value")
	}
	return &c, nil
}

// Under fills the job's unset settings from the config, so the job file wins
// field by field (each timeout on its own).
func (c *Config) Under(j *Job) {
	if j.Engines == nil {
		j.Engines = c.Engines
	}
	if j.Baseline == "" {
		j.Baseline = c.Baseline
	}
	if j.Viewport == nil && j.Viewports == nil {
		// viewport and viewports are one setting: the job's either wins.
		if c.Viewport != nil {
			vp := *c.Viewport
			j.Viewport = &vp
		}
		j.Viewports = append([]Viewport(nil), c.Viewports...)
		if len(j.Viewports) == 0 {
			j.Viewports = nil
		}
	}
	if j.Runs == nil && c.Runs != nil {
		n := *c.Runs
		j.Runs = &n
	}
	for _, f := range []struct {
		job **bool
		cfg *bool
	}{{&j.Probes, c.Probes}, {&j.FontParity, c.FontParity}, {&j.Neutral, c.Neutral}} {
		if *f.job == nil && f.cfg != nil {
			v := *f.cfg
			*f.job = &v
		}
	}
	if c.Timeouts != nil {
		if j.Timeouts == nil {
			j.Timeouts = &Timeouts{}
		}
		if j.Timeouts.NavigationMS == 0 {
			j.Timeouts.NavigationMS = c.Timeouts.NavigationMS
		}
		if j.Timeouts.ScriptMS == 0 {
			j.Timeouts.ScriptMS = c.Timeouts.ScriptMS
		}
	}
	if j.HostID == "" {
		j.HostID = c.HostID
	}
}
