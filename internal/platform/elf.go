package platform

import "debug/elf"

// ReadELF reports properties of the file, not the platform release.
func ReadELF(path string) (elf.FileHeader, error) {
	f, err := elf.Open(path)
	if err != nil {
		return elf.FileHeader{}, err
	}
	defer f.Close()
	return f.FileHeader, nil
}
