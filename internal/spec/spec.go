package spec

import (
	"fmt"
	"os"
	"strings"

	rpm "github.com/gshk99/gorpm"
)

type SpecFile struct {
	Name    string
	Version string
	Release string
	Sources map[int]string
	Patches map[int]string
}

func GetSpecfile(path string) (*SpecFile, error) {
	if !strings.HasSuffix(path, ".spec") {
		return nil, fmt.Errorf("file %q must have .spec extension")
	}

	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}

	if info.IsDir() {
		return nil, fmt.Errorf("%s is a dir", path)
	}

	return parseSpecfile(path)
}

func parseSpecfile(path string) (*SpecFile, error) {
	rc, err := rpm.ReadConfigFiles(nil, nil)
	if err != nil {
		return nil, fmt.Errorf("reading RPM is failed, code: %d, err: %w", rc, err)
	}

	spec := rpm.SpecParse(path, 0)
	if spec == nil {
		return nil, fmt.Errorf("parsing specfile %s is failed", path)
	}
	defer spec.Free()

	header := spec.SourceHeader()
	if header == nil {
		return nil, fmt.Errorf("parsing header of specfile is failed")
	}

	name, err := header.GetString(rpm.RPMTAG_NAME)
	if err != nil {
		return nil, err
	}

	version, err := header.GetString(rpm.RPMTAG_VERSION)
	if err != nil {
		return nil, err
	}

	release, err := header.GetString(rpm.RPMTAG_RELEASE)
	if err != nil {
		return nil, err
	}

	sources, err := spec.Sources(true)
	if err != nil {
		return nil, err
	}

	patches, err := spec.Patches(true)
	if err != nil {
		return nil, err
	}

	parsed := &SpecFile{
		Name:    name,
		Version: version,
		Release: release,
		Sources: sources,
		Patches: patches,
	}

	return parsed, nil
}
