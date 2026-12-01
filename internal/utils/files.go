package utils

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/log"
)

type SeeFile struct {
	Name   string
	Hash   string
	Source string
}

// https://stackoverflow.com/questions/20357223/easy-way-to-unzip-file
func Unzip(src, dest string) error {
	r, err := zip.OpenReader(src)
	if err != nil {
		return err
	}
	defer func() {
		if err := r.Close(); err != nil {
			panic(err)
		}
	}()

	os.MkdirAll(dest, 0755)

	// Closure to address file descriptors issue with all the deferred .Close() methods
	extractAndWriteFile := func(f *zip.File) error {
		rc, err := f.Open()
		if err != nil {
			return err
		}
		defer func() {
			if err := rc.Close(); err != nil {
				panic(err)
			}
		}()

		path := filepath.Join(dest, f.Name)

		// Check for ZipSlip (Directory traversal)
		if !strings.HasPrefix(path, filepath.Clean(dest)+string(os.PathSeparator)) {
			return fmt.Errorf("illegal file path: %s", path)
		}

		if f.FileInfo().IsDir() {
			os.MkdirAll(path, f.Mode())
		} else {
			os.MkdirAll(filepath.Dir(path), f.Mode())
			f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, f.Mode())
			if err != nil {
				return err
			}
			defer func() {
				if err := f.Close(); err != nil {
					panic(err)
				}
			}()

			_, err = io.Copy(f, rc)
			if err != nil {
				return err
			}
		}
		return nil
	}

	for _, f := range r.File {
		err := extractAndWriteFile(f)
		if err != nil {
			return err
		}
	}

	return nil
}

func ParseSeeFiles(response string) ([]SeeFile, error) {
	var filesList []json.RawMessage
	err := json.Unmarshal([]byte(response), &filesList)
	if err != nil {
		log.Errorf("Failed to parse see Files, error: %v", err.Error())
		return nil, err
	}
	var data [][]any
	err = json.Unmarshal(filesList[1], &data)
	if err != nil {
		log.Errorf("Failed to parse see Files, error: %v", err.Error())
		return nil, err
	}

	var files []SeeFile
	for _, file := range data {
		files = append(files, SeeFile{
			Name:   fmt.Sprint(file[0]),
			Hash:   fmt.Sprint(file[1]),
			Source: fmt.Sprint(file[2]),
		})
	}

	return files, nil
}
