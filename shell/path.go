package shell

import (
	"os"
	"path/filepath"
	"strings"
)

type Path struct {
	stack []string
}

func (this Path) push(dir string) (Path) {
	this.stack = append(this.stack, dir)
	return this
}
func (this Path) pop() (Path) {
	if len(this.stack) > 1 {
	    this.stack = this.stack[:len(this.stack)-1]
	}
	return this
}

func (this Path) GetFile(dir string) (string) {
	return this.push(dir).ToString()
}

func (this Path) ExtendPath(dirtyPath string, allowFiles bool, allowNewFolders bool) (Path, ErrorCode) {
	var cleanPath string = filepath.Clean(dirtyPath)
	var path []string = strings.Split(cleanPath, string(os.PathSeparator))
	
	for _, dir := range path {
		info, err := os.Stat(this.GetFile(dir))
		if !allowNewFolders && os.IsNotExist(err) {
			return this, INVALID_PATH_ERROR
		}

		if !allowNewFolders && !allowFiles && !info.IsDir() {
			return this, INVALID_PATH_ERROR
		}

		switch (dir) {
			case ".":
				break
			case "..":
				this = this.pop()
				break
			default:
				this = this.push(dir)
				break
		}
	}

	return this, NO_ERROR
}

func (this Path) ToString() (string) {
	return strings.Join(this.stack, string(os.PathSeparator))
}

/* - Constructor - */
func NewPath(path string) (Path) {
	absPath, _ := filepath.Abs(path)
	startPath := strings.Split(absPath, string(os.PathSeparator))

	return Path{
		startPath,
	}
}