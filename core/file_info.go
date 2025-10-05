package core

import (
	"errors"
	"path/filepath"
)

type FileInfoParam struct {
	InputPath      string
	OutputPath     string
	OutputFilename string
	ExtensionFile  string
}

func NewFileInfo(params FileInfoParam) (*FileInfo, error) {
	return CreateFileInfo(params)
}

func CreateFileInfo(param FileInfoParam) (*FileInfo, error) {

	if len(param.InputPath) == 0 {
		return nil, errors.New("input path is required")
	}

	// base name
	basename := filepath.Base(param.InputPath)

	// dir
	dir := filepath.Dir(param.InputPath)
	if len(param.OutputPath) != 0 {
		dir = param.OutputPath
	}

	// extension
	ext := filepath.Ext(basename)
	if len(param.ExtensionFile) != 0 {
		ext = filterExt(param.ExtensionFile)
	}

	// filename
	filename := basename[:len(basename)-len(ext)]
	if len(param.OutputFilename) != 0 {
		filename = param.OutputFilename
	}

	normalizedDir := getNormalizeDir(param.InputPath, dir)

	return &FileInfo{
			InputPath: param.InputPath,
			OutputDir: normalizedDir,
			Extension: ext,
			Filename:  filename,
		},
		nil
}

type FileInfo struct {
	InputPath string
	OutputDir string
	Filename  string
	Extension string
}

func (f *FileInfo) GetOutput() string {

	return f.OutputDir + f.Filename + f.Extension
}
