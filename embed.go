// Package restoresafe holds the files of the repository root that the
// program embeds.
package restoresafe

import _ "embed"

// ConfigSample is config-SAMPLE.yaml. Package config takes the default value
// and the explanation of each setting from it.
//
//go:embed config-SAMPLE.yaml
var ConfigSample []byte
