package cli

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"strings"

	"github.com/GerMP21/Omnisnap/internal/schema"
)

// configName is the config file read from the working directory
// (settle-public-surface-questions, backlog B7 row 5). Not omnisnap.json,
// which projects already use for job files; parent directories are not
// searched.
const configName = "omnisnap.config.json"

// applyConfig reads the config file, unless --no-config, and fills the job's
// unset settings from it: flags win (o.apply runs after), then the job file,
// then the config, then the defaults (resolve). It returns the path it read,
// "" for none. A missing --config file, an unknown field, pages, output or a
// value out of bounds is a usage error that names the file, before discovery.
func applyConfig(o options, j *schema.Job) (string, error) {
	if o.noConfig {
		if o.set["config"] {
			return "", usageErr("--config and --no-config: give one")
		}
		return "", nil
	}
	path, explicit := o.configPath, o.set["config"]
	if !explicit {
		path = configName
	}
	b, err := os.ReadFile(path)
	if err != nil {
		if !explicit && errors.Is(err, fs.ErrNotExist) {
			return "", nil
		}
		return "", usageErr("config file %s: %v", path, err)
	}
	c, err := schema.DecodeConfig(bytes.NewReader(b))
	if err != nil {
		return "", usageErr("config file %s: %v", path, strings.TrimPrefix(err.Error(), "schema: config: "))
	}
	if err := eitherViewport("config file "+path, c.Viewport, c.Viewports); err != nil {
		return "", err
	}
	// The bounds are resolve's: check them on a job made of the config alone,
	// so the error names the file the value is in.
	alone := &schema.Job{Pages: []schema.PageRef{{URL: "https://example.com/"}}}
	c.Under(alone)
	if err := resolve(alone); err != nil {
		return "", usageErr("config file %s: %s", path, strings.TrimPrefix(err.Error(), errUsage.Error()+": "))
	}
	c.Under(j)
	return path, nil
}
