package platform

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
)

var versionDir = regexp.MustCompile(`^[0-9]+(\.[0-9]+){3}$`)

func List() ([]Candidate, error) { return listUnder("/opt") }

func listUnder(opt string) ([]Candidate, error) {
	var found []Candidate
	// ReadDir sorts by name, so candidates are ordered by branch, arch and version string.
	for _, branch := range []string{"1cv8", "1cv8t"} {
		root := filepath.Join(opt, branch)
		arches, err := os.ReadDir(root)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		for _, arch := range arches {
			if !arch.IsDir() || arch.Name() == "common" || arch.Name() == "conf" {
				continue
			}
			base := filepath.Join(root, arch.Name())
			versions, err := os.ReadDir(base)
			if err != nil {
				return nil, err
			}
			for _, v := range versions {
				if !v.IsDir() || !versionDir.MatchString(v.Name()) {
					continue
				}
				dir := filepath.Join(base, v.Name())
				files, err := executables(dir)
				if err != nil {
					return nil, err
				}
				found = append(found, Candidate{Dir: dir, PathArch: arch.Name(), PathVersion: v.Name(), Executables: files})
			}
		}
	}
	return found, nil
}

func executables(dir string) ([]string, error) {
	var files []string
	for _, name := range []string{"1cv8", "1cv8c", "1cv8ct", "1cv8s", "1cv8st", "1cv8t", "ibcmd"} {
		info, err := os.Stat(filepath.Join(dir, name))
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if info.Mode().IsRegular() && info.Mode().Perm()&0111 != 0 {
			files = append(files, name)
		}
	}
	return files, nil
}
