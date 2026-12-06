package main

import "strings"

// resolveBuildCommit prefers Render's reserved runtime identity because it
// identifies the source selected for the deployed service.
func resolveBuildCommit(linkedCommit, renderCommit string) string {
	if commit := strings.TrimSpace(renderCommit); commit != "" && commit != "unknown" {
		return commit
	}
	if commit := strings.TrimSpace(linkedCommit); commit != "" {
		return commit
	}
	return "unknown"
}
