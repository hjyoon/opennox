//go:build !windows
// +build !windows

package ifs

import (
	"os"
	"path/filepath"
	"strings"
)

func Normalize(path string) string {
	return (*PathLookup)(nil).normalize(path)
}

func (l *PathLookup) normalize(path string) string {
	path = strings.ReplaceAll(path, "\\", string(filepath.Separator))
	if _, err := os.Stat(path); err == nil {
		return path
	}
	// convert to absolute
	abs, err := filepath.Abs(path)
	if err != nil {
		return path
	}
	// normalize recursively
	abs = strings.TrimPrefix(abs, string(filepath.Separator))
	return l.normalizeRecursive("/", abs)
}

func Denormalize(path string) string {
	return strings.ReplaceAll(path, string(filepath.Separator), "\\")
}

func (l *PathLookup) findCaseInsensitive(dir, name string) string {
	exp := strings.ToLower(name)
	if l != nil {
		matches, ok := l.directories[dir]
		if !ok {
			list, err := os.ReadDir(dir)
			if err != nil {
				return name
			}
			matches = make(map[string]string, len(list))
			for _, entry := range list {
				lower := strings.ToLower(entry.Name())
				// Keep the first matching name in ReadDir order.
				if _, exists := matches[lower]; !exists {
					matches[lower] = entry.Name()
				}
			}
			if l.directories == nil {
				l.directories = make(map[string]map[string]string)
			}
			l.directories[dir] = matches
		}
		if match, ok := matches[exp]; ok {
			return match
		}
		return name
	}
	list, err := os.ReadDir(dir)
	if err != nil {
		return name
	}
	for _, fi := range list {
		if strings.ToLower(fi.Name()) == exp {
			return fi.Name()
		}
	}
	return name
}

func (l *PathLookup) normalizeRecursive(base, path string) string {
	sub := strings.SplitN(path, string(filepath.Separator), 2)
	sub[0] = l.findCaseInsensitive(base, sub[0])
	base = filepath.Join(base, sub[0])
	if len(sub) == 1 {
		return base
	}
	return l.normalizeRecursive(base, sub[1])
}
