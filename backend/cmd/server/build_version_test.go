package main

import "testing"

func TestResolveBuildCommit(t *testing.T) {
	tests := []struct {
		name         string
		linkedCommit string
		renderCommit string
		want         string
	}{
		{
			name:         "Render identifies deployed source",
			linkedCommit: "embedded-sha",
			renderCommit: "render-sha",
			want:         "render-sha",
		},
		{
			name:         "embedded build metadata is fallback",
			linkedCommit: "embedded-sha",
			want:         "embedded-sha",
		},
		{
			name:         "unknown provider value uses embedded metadata",
			linkedCommit: "embedded-sha",
			renderCommit: "unknown",
			want:         "embedded-sha",
		},
		{
			name: "explicit unknown fallback",
			want: "unknown",
		},
		{
			name:         "blank values use explicit fallback",
			linkedCommit: " \t",
			renderCommit: " \t",
			want:         "unknown",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := resolveBuildCommit(test.linkedCommit, test.renderCommit); got != test.want {
				t.Fatalf("resolveBuildCommit(%q, %q) = %q, want %q", test.linkedCommit, test.renderCommit, got, test.want)
			}
		})
	}
}
