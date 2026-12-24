// Check expressions with the Go regexp engine used by sing-box before publishing.
package main

import (
	"encoding/json"
	"log"
	"os"
	"regexp"
)

func main() {
	var set struct {
		Version int `json:"version"`
		Rules   []struct {
			Suffix []string `json:"domain_suffix"`
			Regex  []string `json:"domain_regex"`
		} `json:"rules"`
	}
	decoder := json.NewDecoder(os.Stdin)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&set); err != nil {
		log.Fatal(err)
	}
	if set.Version != 3 || len(set.Rules) == 0 {
		log.Fatal("invalid or empty sing-box rule-set")
	}
	for _, rule := range set.Rules {
		if len(rule.Suffix)+len(rule.Regex) == 0 {
			log.Fatal("empty rule")
		}
		for _, expr := range rule.Regex {
			if _, err := regexp.Compile(expr); err != nil {
				log.Fatal(err)
			}
		}
	}
}
