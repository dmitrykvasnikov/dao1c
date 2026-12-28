// Package platform discovers 1C platform installations without starting them.
package platform

// Candidate describes a directory, not a verified installation.
type Candidate struct {
	Dir         string
	PathArch    string
	PathVersion string
	Executables []string
}
