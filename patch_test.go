package gopatch_test

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/SKevo18/gopatch"
	"github.com/stretchr/testify/assert"
)

const (
	testPatchFilePath           = "fixtures/test.gopatch"
	testPatchFileNoCommentsPath = "fixtures/test_nocomment.gopatch"
	testInputDir                = "fixtures/original"
	textWantDir                 = "fixtures/want"
)

func TestPatchDir(t *testing.T) {
	tempOutputDir := t.TempDir()

	patchLines, err := gopatch.ReadPatchFiles([]string{testPatchFilePath, testPatchFileNoCommentsPath})
	if err != nil {
		t.Fatal(err)
	}
	if err := gopatch.PatchDir(testInputDir, tempOutputDir, patchLines); err != nil {
		t.Fatal(err)
	}

	if err := compareDirs(t, tempOutputDir, textWantDir); err != nil {
		t.Fatal(err)
	}
}

func TestPatchLines(t *testing.T) {
	const original = "one\n\\two\nthree"
	tests := []struct {
		name, patch, want string
	}{
		{"lines below a removal", "@ - a.txt 1 0 true\none", "\\two\nthree"},
		{"lines below a removal without collapsing", "@ - a.txt 1 0 false\none", "\n\\two\nthree"},
		{"addition after a removal", "@ - a.txt 1 0 true\none\n@ + a.txt 3 0 true\nTHREE", "\\two\nTHREE"},
		{"original line with a backslash", "@ + a.txt 1 0 true\nONE", "ONE\n\\two\nthree"},
		{"insert before a line with a backslash", "@ + a.txt 2 0 false\nnew", "one\nnew\n\\two\nthree"},
		{"escapes when overwriting", "@ + a.txt 1 0 true\n\\#\n\\@\n\\\n\\\\", "#\n@\n\n\\"},
		{"escapes when inserting", "@ + a.txt 1 0 false\n\\#\n\\@\n\\\n\\\\", "#\n@\n\n\\\none\n\\two\nthree"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inputDir, outputDir := t.TempDir(), t.TempDir()
			patchFile := filepath.Join(t.TempDir(), "test.gopatch")
			for path, content := range map[string]string{filepath.Join(inputDir, "a.txt"): original, patchFile: tt.patch} {
				if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
					t.Fatal(err)
				}
			}

			patchLines, err := gopatch.ReadPatchFile(patchFile)
			if err != nil {
				t.Fatal(err)
			}
			if err := gopatch.PatchDir(inputDir, outputDir, patchLines); err != nil {
				t.Fatal(err)
			}
			have, err := os.ReadFile(filepath.Join(outputDir, "a.txt"))
			if err != nil {
				t.Fatal(err)
			}
			assert.Equal(t, tt.want, string(have))
		})
	}
}

func TestWritePatchFile(t *testing.T) {
	tempOutputDir := t.TempDir()
	tempPatchFile := filepath.Join(tempOutputDir, "test.gopatch")

	patchLines, err := gopatch.ReadPatchFile(testPatchFileNoCommentsPath)
	if err != nil {
		t.Fatal(err)
	}

	if err := gopatch.WritePatchFile(tempPatchFile, patchLines); err != nil {
		t.Fatal(err)
	}

	if err := compareFiles(t, tempPatchFile, testPatchFileNoCommentsPath); err != nil {
		t.Fatal(err)
	}
}

func compareDirs(t *testing.T, have string, want string) error {
	return filepath.Walk(want, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		relPath, err := filepath.Rel(want, path)
		if err != nil {
			return err
		}

		havePath := filepath.Join(have, relPath)
		haveInfo, err := os.Stat(havePath)
		if err != nil {
			return fmt.Errorf("wanted `%s` is missing", havePath)
		}

		if info.IsDir() {
			if haveInfo.IsDir() {
				return nil
			}
			return fmt.Errorf("want %s is not a directory", havePath)
		}

		if !haveInfo.IsDir() {
			if err := compareFiles(t, path, havePath); err != nil {
				return err
			}
		}

		return nil
	})
}

func compareFiles(t *testing.T, havePath string, wantPath string) error {
	haveData, err := os.ReadFile(havePath)
	if err != nil {
		return err
	}
	wantData, err := os.ReadFile(wantPath)
	if err != nil {
		return err
	}

	if !assert.Equal(t, string(wantData), string(haveData)) {
		return fmt.Errorf("files %s do not match", havePath)
	}

	return nil
}
