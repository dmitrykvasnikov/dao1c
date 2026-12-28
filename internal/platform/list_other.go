//go:build !linux

package platform

import "errors"

func List() ([]Candidate, error) {
	return nil, errors.New("поиск платформ пока доступен только на Linux")
}
