package scan

type Finding struct {
	Rule    string `json:"rule"`
	Level   string `json:"level"`
	Path    string `json:"path"`
	Line    int    `json:"line"`
	Message string `json:"message"`
}

type Report struct {
	Version  string    `json:"version"`
	Findings []Finding `json:"findings"`
}

type config struct {
	Exclude []string            `json:"exclude"`
	Ignore  map[string][]string `json:"ignore"`
}

const version = "1.1.0"

var ruleDescriptions = map[string]string{
	"actions/permissions":             "Workflows must declare top-level permissions.",
	"actions/write-all":               "Workflows must not grant write-all permissions.",
	"actions/unpinned-use":            "Actions must use a full commit SHA.",
	"actions/checkout-credentials":    "Checkout steps must disable persisted credentials.",
	"actions/untrusted-interpolation": "Run steps must not interpolate event data directly.",
	"actions/job-timeout":             "Workflow jobs must declare a timeout.",
	"docker/mutable-base":             "Container base images must use a digest.",
	"docker/nonroot-user":             "The final container stage must declare a non-root user.",
	"repo/credential-content":         "Known credential formats must not appear in repository content.",
	"repo/private-key-content":        "Private key material must not appear in repository content.",
	"repo/sensitive-file":             "Sensitive local files and private keys must not be committed.",
	"repo/shell-file":                 "Shell script files are not permitted.",
}
