package plat

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
)

var commitPattern = regexp.MustCompile(`^[0-9a-f]{40}$`)

func updateCommand(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("update", flag.ContinueOnError)
	fs.SetOutput(stderr)
	dir := fs.String("dir", ".", "project directory")
	write := fs.Bool("write", false, "replace platform.json after previewing changes")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return errors.New("unexpected positional arguments")
	}

	path := filepath.Join(*dir, manifestName)
	current, info, err := readManifest(path)
	if err != nil {
		return err
	}
	desired, err := buildManifest(current.Project, current.Stack, joinCapabilities(current.Capabilities))
	if err != nil {
		return err
	}
	if !equalStrings(current.Capabilities, desired.Capabilities) {
		return errors.New("capabilities must be unique and sorted")
	}
	if err := validateUpgradeableRefs(current.Assets, desired.Assets); err != nil {
		return err
	}

	changes := 0
	for i := range current.Assets {
		if current.Assets[i].Commit != desired.Assets[i].Commit {
			changes++
			fmt.Fprintf(stdout, "update: %s %s -> %s\n", current.Assets[i].Name, current.Assets[i].Commit, desired.Assets[i].Commit)
		}
	}
	if changes == 0 {
		fmt.Fprintln(stdout, "ok: platform.json already matches the catalog")
		return nil
	}
	if !*write {
		fmt.Fprintln(stdout, "review: rerun with -write to replace platform.json")
		return nil
	}
	if err := replaceManifest(path, desired, info.Mode().Perm()); err != nil {
		return err
	}
	fmt.Fprintf(stdout, "updated: %s (%d asset references)\n", path, changes)
	return nil
}

func readManifest(path string) (Manifest, os.FileInfo, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return Manifest{}, nil, fmt.Errorf("inspect manifest: %w", err)
	}
	if !info.Mode().IsRegular() {
		return Manifest{}, nil, errors.New("manifest must be a regular file")
	}
	if info.Size() > 1<<20 {
		return Manifest{}, nil, errors.New("manifest exceeds 1 MiB")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return Manifest{}, nil, fmt.Errorf("read manifest: %w", err)
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var manifest Manifest
	if err := dec.Decode(&manifest); err != nil {
		return Manifest{}, nil, fmt.Errorf("decode manifest: %w", err)
	}
	if dec.Decode(&struct{}{}) != io.EOF {
		return Manifest{}, nil, errors.New("manifest must contain one JSON value")
	}
	if manifest.Schema != 1 {
		return Manifest{}, nil, fmt.Errorf("unsupported schema %d", manifest.Schema)
	}
	return manifest, info, nil
}

func validateUpgradeableRefs(current, desired []Ref) error {
	if len(current) != len(desired) {
		return errors.New("asset names and URLs do not match the catalog for this selection")
	}
	for i := range current {
		if current[i].Name != desired[i].Name || current[i].URL != desired[i].URL {
			return errors.New("asset names and URLs do not match the catalog for this selection")
		}
		if !commitPattern.MatchString(current[i].Commit) {
			return fmt.Errorf("asset %s commit must be a lowercase 40-character hash", current[i].Name)
		}
	}
	return nil
}

func replaceManifest(path string, manifest Manifest, mode os.FileMode) error {
	data, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	tmp, err := os.CreateTemp(filepath.Dir(path), ".platform-*.json")
	if err != nil {
		return fmt.Errorf("create replacement: %w", err)
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)
	if err = tmp.Chmod(mode); err == nil {
		_, err = tmp.Write(data)
	}
	if err == nil {
		err = tmp.Sync()
	}
	closeErr := tmp.Close()
	if err == nil {
		err = closeErr
	}
	if err != nil {
		return fmt.Errorf("write replacement: %w", err)
	}
	if err := os.Rename(tmpPath, path); err != nil {
		return fmt.Errorf("replace manifest: %w", err)
	}
	return nil
}
