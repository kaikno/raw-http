package server

import (
	"strconv"
	"strings"
)

func selectEncoding(header string) string {
	weights := parseWeights(header)
	gzip, explicit := weights["gzip"]
	if !explicit {
		gzip = weights["*"]
	}
	if gzip > 0 && gzip >= weights["identity"] {
		return "gzip"
	}
	if excludesIdentity(weights) {
		return ""
	}
	return "identity"
}

func excludesIdentity(weights map[string]int) bool {
	if weight, ok := weights["identity"]; ok {
		return weight == 0
	}
	weight, ok := weights["*"]
	return ok && weight == 0
}

func parseWeights(header string) map[string]int {
	weights := make(map[string]int)
	for _, item := range strings.Split(header, ",") {
		name, parameter, weighted := strings.Cut(item, ";")
		weight := 1000
		if weighted {
			weight = quality(strings.TrimSpace(parameter))
		}
		weights[strings.ToLower(strings.TrimSpace(name))] = weight
	}
	return weights
}

// HTTP quality values have at most three decimal places (RFC 9110 §12.4.2).
func quality(parameter string) int {
	name, value, ok := strings.Cut(parameter, "=")
	if !ok || !strings.EqualFold(name, "q") {
		return 0
	}
	whole, fraction, _ := strings.Cut(value, ".")
	if (whole != "0" && whole != "1") || len(fraction) > 3 {
		return 0
	}
	thousandths, err := strconv.Atoi(whole + fraction + strings.Repeat("0", 3-len(fraction)))
	if err != nil || thousandths > 1000 {
		return 0
	}
	return thousandths
}
