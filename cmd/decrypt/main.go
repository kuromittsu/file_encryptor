package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/kuromittsu/file_encryptor/core"
)

var (
	key            string
	inputPath      string
	outputPath     string
	outputFilename string
	extensionFile  string

	isDeleteOldFile bool
)

func init() {

	flag.StringVar(&key, "key", "defaultvalue32bytes0000000000000", "key to process decrypt")
	flag.StringVar(&inputPath, "input", "", "path to input file location (absolute/relative path with FILENAME AND EXTENSION)")
	flag.StringVar(&outputPath, "output", "", "path to output file location (absolute/relative path with NO FILANAME AND EXTENSION)")
	flag.StringVar(&outputFilename, "filename", "", "set output filename WITHOUT EXTENSION")
	flag.StringVar(&extensionFile, "ext", "", "set extension for encrypted file")

	flag.BoolVar(&isDeleteOldFile, "del", false, "delete old file (input)")
}

func main() {

	flag.Parse()

	if len(key) == 0 {
		fmt.Printf("[invalid] | %s\n", "key ( -key ) is required")
		os.Exit(0)
	}

	if err := core.CheckKey(key); err != nil {
		fmt.Printf("[invalid] | %v\n", err)
		os.Exit(0)
	}

	if len(inputPath) == 0 {
		fmt.Printf("[invalid] | %s\n", "input path ( -input ) is required")
		os.Exit(0)
	}

	if len(extensionFile) == 0 {
		fmt.Printf("[invalid] | %s\n", "extension output file ( -ext ) is required")
		os.Exit(0)
	}

	fileInfo, err := core.NewFileInfo(core.FileInfoParam{
		InputPath:      inputPath,
		OutputPath:     outputPath,
		OutputFilename: outputFilename,
		ExtensionFile:  extensionFile,
	})
	if err != nil {
		fmt.Printf("[error] | %v\n", err)
		os.Exit(0)
	}

	if err := core.Decyrpt([]byte(key), *fileInfo); err != nil {
		fmt.Printf("[failed] | %v\n", err)
		os.Exit(0)
	}

	if isDeleteOldFile {
		core.DeleteFile(fileInfo.InputPath)
	}

	fmt.Printf("[success] | output file : %s\n", fileInfo.GetOutput())
	os.Exit(0)
}
