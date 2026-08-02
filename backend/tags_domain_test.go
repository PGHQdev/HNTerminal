package main

import (
	"reflect"
	"testing"
)

func TestDomainTagsGitHub(t *testing.T) {
	if got := domainTags(normalizeHost("www.GitHub.com")); !reflect.DeepEqual(got, []string{"open-source"}) {
		t.Fatalf("got %v", got)
	}
}
