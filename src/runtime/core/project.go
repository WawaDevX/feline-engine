/* ￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣
| Copyright (C) 2026 WawaDev
|
| unauthorized redistribution, modification,
| or resale of this software without permission
| from the original author is prohibited
|
| crafted with suffering and tea <3
\＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿*/

package core

// ProjectFiles holds all files extracted from a zip project in memory.
var ProjectFiles map[string][]byte

// GetProjectFile returns the contents of a file from the in-memory project.
// Returns nil if the file doesn't exist.
func GetProjectFile(path string) []byte {
	if ProjectFiles == nil {
		return nil
	}
	return ProjectFiles[path]
}
