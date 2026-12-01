package main

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"os/exec"
	"slices"
	"strings"
)

type dpkgFacts struct {
	Packages []dpkgPackage `json:"packages"`
}

// dpkgPackage holds what dpkg-query reports for one package. Status is kept
// as is ("install ok installed", "deinstall ok config-files"): which states
// count as installed is the consumer's call.
type dpkgPackage struct {
	Name          string `json:"name"`
	Architecture  string `json:"architecture,omitempty"`
	Version       string `json:"version,omitempty"`
	Status        string `json:"status"`
	SourceName    string `json:"source_name,omitempty"`
	SourceVersion string `json:"source_version,omitempty"`
}

// queryFormat asks dpkg-query for one tab-separated line per package. The
// escapes are dpkg-query's (dpkg-query(1), --showformat), not Go's. None of
// these fields can hold a tab or a newline.
// source:Package and source:Version, not the Source field: dpkg leaves
// Source out when it equals the package, and writes "name (version)" when
// only the version differs; the virtual fields always hold one value each.
const queryFormat = `${Package}\t${Architecture}\t${Version}\t${Status}\t${source:Package}\t${source:Version}\n`

const queryFields = 6

// queryDpkg runs dpkg-query, the interface dpkg offers to scripts, rather
// than reading /var/lib/dpkg/status, dpkg's own database.
// No timeout: dpkg-query only reads and does not wait for dpkg's locks.
func queryDpkg() ([]byte, error) {
	var stderr bytes.Buffer
	cmd := exec.Command("dpkg-query", "-W", "-f="+queryFormat)
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("dpkg-query: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	return out, nil
}

// parsePackages reads the lines queryFormat asks for. A line of another
// shape stops the run: a package missing from the output would look like
// one not on the host.
func parsePackages(out []byte) ([]dpkgPackage, error) {
	lines := strings.Split(strings.TrimSuffix(string(out), "\n"), "\n")
	if len(lines) == 1 && lines[0] == "" {
		return nil, errors.New("dpkg-query reported no package")
	}
	packages := make([]dpkgPackage, 0, len(lines))
	for n, line := range lines {
		f := strings.Split(line, "\t")
		if len(f) != queryFields || f[0] == "" || f[3] == "" {
			return nil, fmt.Errorf("dpkg-query line %d: want %d fields with a name and a status: %q", n+1, queryFields, line)
		}
		packages = append(packages, dpkgPackage{
			Name:          f[0],
			Architecture:  f[1],
			Version:       f[2],
			Status:        f[3],
			SourceName:    f[4],
			SourceVersion: f[5],
		})
	}
	// Sorted here, not left to dpkg-query, so that two runs on an unchanged
	// host print the same line apart from generated_at whatever its order.
	slices.SortFunc(packages, func(a, b dpkgPackage) int {
		return cmp.Or(cmp.Compare(a.Name, b.Name), cmp.Compare(a.Architecture, b.Architecture))
	})
	return packages, nil
}
