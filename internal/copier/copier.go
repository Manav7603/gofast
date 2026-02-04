package copier

import (
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// CopyFSFromRoot copies the tree from src under rootPath (e.g. "base" or "backend/gin/template")
// into destDir. Walks from "." and only copies paths under rootPath so embed.FS works (no opening dirs as files).
func CopyFSFromRoot(src fs.FS, rootPath, destDir string) error {
	rootPath = strings.TrimPrefix(rootPath, "./")
	prefix := rootPath + "/"
	return fs.WalkDir(src, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		underRoot := path == rootPath || strings.HasPrefix(path, prefix)
		if !underRoot {
			if d.IsDir() && path != "." && !strings.HasPrefix(rootPath, path+"/") {
				return fs.SkipDir
			}
			return nil
		}
		var rel string
		if path == rootPath {
			rel = ""
		} else {
			rel = strings.TrimPrefix(path, prefix)
		}
		fullDest := filepath.Join(destDir, rel)
		if d.IsDir() {
			return os.MkdirAll(fullDest, 0755)
		}
		if err := copyFile(src, path, fullDest); err != nil {
			return err
		}
		return nil
	})
}

func copyFile(src fs.FS, srcPath, destPath string) error {
	f, err := src.Open(srcPath)
	if err != nil {
		return err
	}
	defer f.Close()

	if err := os.MkdirAll(filepath.Dir(destPath), 0755); err != nil {
		return err
	}
	out, err := os.Create(destPath)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, f)
	return err
}
