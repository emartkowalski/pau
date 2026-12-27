package main

import (
	"path/filepath"
	"strings"
	"io/fs"
	"fmt"
	"os"
	"pau/src/syntax"
)

var localVersion string = "v0.4.0"

func main() {

	if len(os.Args) < 2 {
		fmt.Printf("not enougth arguments\n")
		os.Exit(1)
	}

	// subcomand := os.Args[0]
	subcomand := os.Args[1]
	switch subcomand {
	case "run":
		if len(os.Args) < 3 {
			fmt.Printf("not enougth arguments\n")
			os.Exit(1)
		}

		switch os.Args[2] {
		case ".":
			dir, err := os.ReadDir(".")
			if err != nil {
				fmt.Println(err)
				os.Exit(1)
			}

			for _, file := range dir {
				if !file.IsDir() && filepath.Ext(file.Name()) == ".pau" {
					generate_HTML_File(file.Name())
				}
			}
			os.Exit(0)

		case "./...":
			localDir, _ := filepath.Abs(".")
			err := filepath.WalkDir(localDir, func(fullPath string, file fs.DirEntry, err error) error {
				if err != nil {
					return err
				}

				if file.IsDir() && strings.HasPrefix(file.Name(), ".") {
					return fs.SkipDir
				}

				if !file.IsDir() && filepath.Ext(file.Name()) == ".pau" {
					generate_HTML_File(fullPath)
				}

				return nil
			})
			if err != nil {
				fmt.Println(err)
				os.Exit(1)
			}
		default:
			targetFile, err := filepath.Abs(os.Args[2])
			if err != nil {
				fmt.Println(err)
				os.Exit(1)
			}

			file, err := os.Stat(targetFile)
			if err != nil {
				fmt.Printf("file not found %s\n", err)
				os.Exit(1)
			}

			if file.IsDir() {
				fmt.Printf("You forgive a file\n %q", targetFile)
				os.Exit(0)
			}

			if !file.IsDir() {
				// if filepath.Ext(abs) != ".pau" {
				// 	fmt.Printf("it's not .pau file! %q", abs)
				// 	os.Exit(1)
				// }
				generate_HTML_File(targetFile)
				os.Exit(0)
			}

			os.Exit(1)
		}

	case "update", "-update":
		exePath, err := os.Executable()
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		exeDir := filepath.Dir(exePath)

		rs := NewGHRelease("emartkowalski", "pau")
		isNeedUpdate, err := rs.IsNeedUpdate()
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		if isNeedUpdate == false {
			fmt.Printf("There is nothing to update!\n")
			os.Exit(0)
		}

		err = rs.Update("pau-windows-amd64.zip", exeDir)
		if err != nil {
			fmt.Printf("%v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Updated %s --> %s\n", localVersion, rs.TagName)
		os.Exit(0)

	case "-h", "-help", "help":
		fmt.Println("=== help ===")
		fmt.Println("=== run")
		fmt.Println("	run 'pathToFile.pau'")
		fmt.Println("	run .")
		os.Exit(0)
	case  "-v", "-version", "version":
		fmt.Printf("pau version %v\n", localVersion)
		os.Exit(0)
	default:
		fmt.Printf("unknown command %q\n", subcomand)
		os.Exit(1)
	}

}

func generate_HTML_File(filePau string) {

	content, err := os.ReadFile(filePau)
	if err != nil {
		fmt.Printf("read file failed! %v\n", err)
		os.Exit(1)
	}
	lexer := syntax.NewLexer(string(content))
	parser := syntax.NewParser(lexer, filePau)
	nodes, err := parser.Parse()
	if err != nil {
		fmt.Printf("%v\n", err)
		os.Exit(1)
	}

	// for _, node := range nodes {
	// 	fmt.Print(node.String())
	// }
	ext := filepath.Ext(filePau)
	fileHTML := strings.TrimSuffix(filePau, ext) + ".html"

	file, err := os.Create(fileHTML)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	defer file.Close()

	for _, node := range nodes {
		_, err := file.WriteString(node.String())
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
	}
	fmt.Println("======= done! =======")
	fmt.Printf("path to file %s\n", fileHTML)

}