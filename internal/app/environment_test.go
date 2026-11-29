package app

import "testing"

func TestAboutURLs(t *testing.T) {
	for _, tc := range []struct {
		name string
		got  string
		want string
	}{
		{"website", websiteURL, "https://gythialy.github.io/fermata/"},
		{"source", sourceURL, "https://github.com/gythialy/fermata"},
		{"report", issuesURL, "https://github.com/gythialy/fermata/issues/new"},
	} {
		if tc.got != tc.want {
			t.Errorf("%s URL = %q, want %q", tc.name, tc.got, tc.want)
		}
	}
}
