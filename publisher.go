package apresentacao

import (
	"os"
)

func GetFilesPaths(dirPath string) (*[]string, error) {
	dir, err := os.ReadDir(dirPath)
	if err != nil {
		return nil, err
	}

	var filePaths []string
	for _, entry := range dir {
		if entry.IsDir() {
			continue
		}
		filePaths = append(filePaths, dirPath+"/"+entry.Name())
	}

	return &filePaths, nil
}
