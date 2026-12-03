package main

import (
	_ "embed"
	"encoding/json"
	"strings"
)

//go:embed oxford3000.json
var oxford3000JSON []byte

//go:embed oxford5000.json
var oxford5000JSON []byte

var oxford3000 map[string]struct{}
var oxford5000 map[string]struct{}

func init() {
	var oxford3000Words []string
	var oxford5000Words []string

	if err := json.Unmarshal(oxford3000JSON, &oxford3000Words); err != nil {
		panic(err)
	}

	if err := json.Unmarshal(oxford5000JSON, &oxford5000Words); err != nil {
		panic(err)
	}

	oxford3000 = make(map[string]struct{}, len(oxford3000Words))
	oxford5000 = make(map[string]struct{}, len(oxford5000Words))

	for _, word := range oxford3000Words {
		oxford3000[strings.ToLower(word)] = struct{}{}
	}

	for _, word := range oxford5000Words {
		oxford5000[strings.ToLower(word)] = struct{}{}
	}
}

func IsOxford3000(word string) bool {
	_, ok := oxford3000[strings.ToLower(word)]
	return ok
}

func IsOxford5000(word string) bool {
	_, ok := oxford5000[strings.ToLower(word)]
	return ok
}
