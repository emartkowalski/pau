//go:build ignore

package main

import (
	"path/filepath"
	"strings"
	"io/fs"
	"fmt"
	"os"

)

func main() {
	localDir, _ := filepath.Abs(".")
	err := filepath.WalkDir(localDir, func(fullPath string, file fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

			if file.IsDir() && strings.HasPrefix(file.Name(), ".") {
				return fs.SkipDir
			}

			if !file.IsDir() && filepath.Ext(file.Name()) == ".html" {
				err := os.Remove(fullPath)
				if err != nil {
					fmt.Println("remove error: ", err)
				}
			}

			return nil

	})
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	
}
