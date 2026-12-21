package scan

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

func Render(report Report, format string) ([]byte, error) {
	switch format {
	case "text":
		var out strings.Builder
		for _, finding := range report.Findings {
			fmt.Fprintf(&out, "%s:%d: %s: %s\n", finding.Path, finding.Line, finding.Rule, finding.Message)
		}
		fmt.Fprintf(&out, "secbox: %d finding(s)\n", len(report.Findings))
		return []byte(out.String()), nil
	case "json":
		return json.MarshalIndent(report, "", "  ")
	case "sarif":
		return renderSARIF(report)
	default:
		return nil, fmt.Errorf("unknown format %q", format)
	}
}

func renderSARIF(report Report) ([]byte, error) {
	type rule struct {
		ID               string `json:"id"`
		ShortDescription struct {
			Text string `json:"text"`
		} `json:"shortDescription"`
	}
	type location struct {
		PhysicalLocation struct {
			ArtifactLocation struct {
				URI string `json:"uri"`
			} `json:"artifactLocation"`
			Region struct {
				StartLine int `json:"startLine"`
			} `json:"region"`
		} `json:"physicalLocation"`
	}
	type result struct {
		RuleID  string `json:"ruleId"`
		Level   string `json:"level"`
		Message struct {
			Text string `json:"text"`
		} `json:"message"`
		Locations []location `json:"locations"`
	}
	type driver struct {
		Name           string `json:"name"`
		Version        string `json:"version"`
		InformationURI string `json:"informationUri"`
		Rules          []rule `json:"rules"`
	}
	type run struct {
		Tool struct {
			Driver driver `json:"driver"`
		} `json:"tool"`
		Results []result `json:"results"`
	}
	type sarif struct {
		Version string `json:"version"`
		Schema  string `json:"$schema"`
		Runs    []run  `json:"runs"`
	}

	ids := make([]string, 0, len(ruleDescriptions))
	for id := range ruleDescriptions {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	rules := make([]rule, 0, len(ids))
	for _, id := range ids {
		item := rule{ID: id}
		item.ShortDescription.Text = ruleDescriptions[id]
		rules = append(rules, item)
	}
	results := make([]result, 0, len(report.Findings))
	for _, finding := range report.Findings {
		item := result{RuleID: finding.Rule, Level: finding.Level, Locations: []location{{}}}
		item.Message.Text = finding.Message
		item.Locations[0].PhysicalLocation.ArtifactLocation.URI = finding.Path
		item.Locations[0].PhysicalLocation.Region.StartLine = finding.Line
		results = append(results, item)
	}
	r := run{Results: results}
	r.Tool.Driver = driver{Name: "secbox", Version: version, InformationURI: "https://github.com/1cbyc/SRE/security/secbox", Rules: rules}
	return json.MarshalIndent(sarif{Version: "2.1.0", Schema: "https://json.schemastore.org/sarif-2.1.0.json", Runs: []run{r}}, "", "  ")
}
