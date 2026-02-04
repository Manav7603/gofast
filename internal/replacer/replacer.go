package replacer

import (
	"os"
	"path/filepath"
	"strings"
)

// Replace walks dir recursively and replaces each key in context with its value
// in text files. Binary extensions are skipped.
func Replace(dir string, context map[string]string) error {
	return filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		ext := strings.ToLower(filepath.Ext(path))
		if binaryExt(ext) {
			return nil
		}
		return replaceInFile(path, context)
	})
}

func binaryExt(ext string) bool {
	switch ext {
	case ".png", ".jpg", ".jpeg", ".gif", ".ico", ".pdf", ".zip", ".tar", ".gz",
		".exe", ".dll", ".so", ".woff", ".woff2", ".ttf", ".eot", ".otf":
		return true
	}
	return false
}

func replaceInFile(path string, context map[string]string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	content := string(data)
	var changed bool
	for k, v := range context {
		if strings.Contains(content, k) {
			content = strings.ReplaceAll(content, k, v)
			changed = true
		}
	}
	if !changed {
		return nil
	}
	return os.WriteFile(path, []byte(content), 0644)
}
