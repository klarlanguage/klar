package klarnew

import (
	"archive/zip"
	"cmp"
	"encoding/json/v2"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/klarlanguage/klar/internal/cli"
	"github.com/klarlanguage/klar/internal/cli/ansi"
	"github.com/klarlanguage/klar/internal/module"
	"github.com/klarlanguage/klar/internal/remote"
	"golang.org/x/sync/errgroup"
)

// See the README.md in this folder on how scaffolding works.
func create(i *createInfo) {
	templateDir, err := getTemplateRepo()
	if err != nil {
		cli.Failure("Failed to get package template:", err)
	}

	var wg errgroup.Group
	createError := func(path string, err error) {
		path = filepath.Join(i.dir, path)
		cli.FailureDetailf("Failed to write to %q: ", err.Error())
	}

	// 0. Create target folder
	if err := os.MkdirAll(i.dir, 0o755); err != nil {
		createError(".", err)
	}

	// 1. '.klar' folder if enabled
	if (i.flags & localCache) != 0 {
		if err := os.Mkdir(filepath.Join(i.dir, module.LocalDataDir), 0o755); err != nil {
			createError(module.LocalDataDir, err)
		}
	}

	// TODO: If a file from the template doesn't exist:
	// 1. Redownload the template and try again
	// 2. If it still doesn't exist, the Klar CLI is out of sync with the template
	// layout. Just tell the user to upgrade or file an issue.

	// 2. Base project (command/library)
	wg.Go(func() error {
		baseDirName := "library"
		if i.exec {
			baseDirName = "command"
		}
		return copyDir(templateDir, baseDirName, i.dir, i)
	})

	// 3. Top-level readme
	wg.Go(func() error {
		return copyFile(
			filepath.Join(templateDir, "README.md"),
			filepath.Join(i.dir, "README.md"), i,
		)
	})

	// 4. Extras
	for _, extra := range []struct {
		path string
		flag flags
	}{
		{"extras/klarbuild", addKlarBuild},
		{"extras/github-ci", addGitHubAction},
	} {
		if (i.flags & extra.flag) != 0 {
			wg.Go(func() error { return copyDir(templateDir, extra.path, i.dir, i) })
		}
	}

	// 5. Initialize a Git repo
	if (i.flags & initGitRepo) != 0 {
		wg.Go(func() error {
			// Remove the previous Git repository
			// TODO: Maybe we could ask them first
			if err := os.RemoveAll(filepath.Join(i.dir, ".git")); err != nil {
				return err
			}
			cmd := exec.Command("git", "init")
			cmd.Dir = i.dir
			out, err := cmd.CombinedOutput()
			if err != nil {
				return cli.StyledErrorf(
					true, "<**>Command 'git init' failed with exit code %d</**>\n\n"+"<r>%s</r>", cmd.ProcessState.ExitCode(), out,
				)
			}
			return nil
		})
	}

	// 6. License
	// TODO

	if err := wg.Wait(); err != nil {
		cli.Failure("Failed to create project:", err)
	}
}

// Scaffolding
// =========

// The contents of the source are copied to the target
func copyDir(templateDir, child, to string, i *createInfo) error {
	baseDir := filepath.Join(templateDir, child)
	return filepath.WalkDir(filepath.Join(templateDir, child), func(
		path string, d fs.DirEntry, err error,
	) error {
		basePath, err := filepath.Rel(baseDir, path)
		if err != nil {
			panic(err)
		}
		// Delete test files when adding tests are disabled
		switch {
		case i.flags&addTests != 0:
		case d.Name() == module.TestDir:
			fmt.Println("skipped test dir", path)
			return filepath.SkipDir
		case strings.HasSuffix(d.Name(), ".test.klar"):
			fmt.Println("skipped test file", path)
			return nil
		}
		targetPath := i.variableReplacer().Replace(filepath.Join(to, basePath))
		if d.IsDir() {
			return os.MkdirAll(targetPath, 0o755)
		}
		return copyFile(path, targetPath, i)
	})
}

func copyFile(from, targetPath string, i *createInfo) error {
	targetPath = i.variableReplacer().Replace(targetPath)
	// TODO: Multiple files will have to be stored in memory, though
	// not at the same time (GC delay is a thing). Probably find
	// a way to replace portions of the file while streaming.
	b, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	b = []byte(i.varReplacer.Replace(string(b)))
	return os.WriteFile(targetPath, b, 0o666)
}

func (i *createInfo) variableReplacer() *strings.Replacer {
	if i.varReplacer == nil {
		// Kebab-case name for commands
		var kebabName strings.Builder
		for _, r := range i.pkgName {
			if unicode.IsUpper(r) {
				kebabName.WriteByte('-')
				kebabName.WriteRune(unicode.ToLower(r))
			}
		}

		i.varReplacer = strings.NewReplacer(
			"%name", strings.ToLower(i.pkgName), // Module name
			"%pkgName", i.pkgName,
			"%cmdName", kebabName.String(), // In kebab-case
			"%license", "MIT", // TODO
			"%klarVersion", cli.KlarVersion,
		)
	}
	return i.varReplacer
}

// Template Downloading
// ==========

const TemplateRepoName = "klarlanguage/template-project"

// getTemplateRepo returns the file path of the downloaded [template-project] repo.
// If it hasn't been downloaded to disk yet, getTemplateRepo downloads it from GitHub.
//
// [template-project]: https://github.com/klarlanguage/template-project
func getTemplateRepo() (string, error) {
	dataDir, err := module.KlarDataDir()
	if err != nil {
		return "", err
	}
	templatePath := filepath.Join(dataDir, "packageTemplate")
	if _, err := os.Stat(templatePath); err != nil {
		// Download from GitHub and extract
		if err = downloadTemplateRepo(templatePath); err != nil {
			return "", fmt.Errorf("download template: %w", err)
		}
	}
	return templatePath, nil
}

func downloadTemplateRepo(templatePath string) error {
	println("dl")
	ansi.TagPrintfln(
		"<d>Downloading template from <w!>https://github.com/%s</w!>...</>",
		TemplateRepoName,
	)
	f, err := os.CreateTemp("", "klar-package-template")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())

	res, err := http.Get(remote.RepoZIPDownloadURL(TemplateRepoName))
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if _, err := io.Copy(f, res.Body); err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("failed to write to %s: %w", f.Name(), err)
	}

	zr, err := zip.OpenReader(f.Name())
	if err != nil {
		return fmt.Errorf("failed to open %s: %w", f.Name(), err)
	}
	defer zr.Close()
	for _, entry := range zr.File {
		// The zip contains a folder where the rest of the files are
		_, baseName, _ := strings.Cut(entry.Name, "/")
		if baseName == "" {
			if strings.HasSuffix(entry.Name, "/") {
				continue // The folder we're trying to strip
			}
			panic(fmt.Sprintf("expected path %q in template zip to be in a folder", entry.Name))
		}
		if entry.Mode().IsDir() {
			if err := os.MkdirAll(filepath.Join(templatePath, baseName), 0o755); err != nil {
				return err
			}
			continue
		}
		targetPath := filepath.Join(templatePath, baseName)
		if err := os.MkdirAll(filepath.Dir(targetPath), 0o755); err != nil {
			return err
		}
		zipFile, err := entry.Open()
		if err != nil {
			return err
		}
		targetFile, err := os.Create(targetPath)
		if err != nil {
			return err
		}
		_, writeErr := io.Copy(targetFile, zipFile)
		if err := cmp.Or(writeErr, targetFile.Close(), zipFile.Close()); err != nil {
			return fmt.Errorf("failed to write to %s: %w", targetPath, err)
		}
	}

	// Store a file in the template dir containing a revision hash for update checking
	return writeTemplateRepoRevision(templatePath)
}

// Path to the file that contains the downloaded commit hash of the
// template repo ([TemplateRepoName]), relative to the template directory.
const TemplateRepoRevisionFile = ".revision"

func writeTemplateRepoRevision(templatePath string) error {
	// We're using the /repos endpoint because it returns shorter data than
	// /commits[?per_page=1]
	res, err := http.Get("https://api.github.com/repos/" + TemplateRepoName + "/branches")
	if err != nil {
		return err
	}
	defer res.Body.Close()
	var branches []struct {
		Name   string `json:"name"`
		Commit struct {
			SHA string `json:"sha"`
		} `json:"commit"`
	}
	if err := json.UnmarshalRead(res.Body, &branches); err != nil {
		return err
	}
	var hash string
	for _, br := range branches {
		if br.Name == "main" {
			hash = br.Commit.SHA
		}
	}

	// Write the file
	revFilePath := filepath.Join(templatePath, TemplateRepoRevisionFile)
	if err := os.WriteFile(revFilePath, []byte(hash), 0o644); err != nil {
		return fmt.Errorf("failed to write revision: %w", err)
	}
	return nil
}
