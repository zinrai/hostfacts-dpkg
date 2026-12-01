package main

import (
	"slices"
	"strings"
	"testing"
)

// Lines in the shape queryFormat asks for and dpkg-query 1.22 writes:
// a package in two architectures (i386 first, so that order by name alone
// shows), one removed with its configuration left, and a source package of
// another name and version.
const dpkgOutput = "zlib1g\ti386\t1:1.3.dfsg+really1.3.1-1+b1\tinstall ok installed\tzlib\t1:1.3.dfsg+really1.3.1-1\n" +
	"bash\tamd64\t5.2.37-2+b9\tinstall ok installed\tbash\t5.2.37-2\n" +
	"zlib1g\tamd64\t1:1.3.dfsg+really1.3.1-1+b1\tinstall ok installed\tzlib\t1:1.3.dfsg+really1.3.1-1\n" +
	"rsyslog\tamd64\t8.2504.0-1\tdeinstall ok config-files\trsyslog\t8.2504.0-1\n"

func TestEveryPackageIsListedAsDpkgQueryReportedIt(t *testing.T) {
	packages, err := parsePackages([]byte(dpkgOutput))
	if err != nil {
		t.Fatal(err)
	}

	want := []dpkgPackage{
		{Name: "bash", Architecture: "amd64", Version: "5.2.37-2+b9", Status: "install ok installed", SourceName: "bash", SourceVersion: "5.2.37-2"},
		{Name: "rsyslog", Architecture: "amd64", Version: "8.2504.0-1", Status: "deinstall ok config-files", SourceName: "rsyslog", SourceVersion: "8.2504.0-1"},
		{Name: "zlib1g", Architecture: "amd64", Version: "1:1.3.dfsg+really1.3.1-1+b1", Status: "install ok installed", SourceName: "zlib", SourceVersion: "1:1.3.dfsg+really1.3.1-1"},
		{Name: "zlib1g", Architecture: "i386", Version: "1:1.3.dfsg+really1.3.1-1+b1", Status: "install ok installed", SourceName: "zlib", SourceVersion: "1:1.3.dfsg+really1.3.1-1"},
	}
	if !slices.Equal(packages, want) {
		t.Errorf("packages =\n%+v\nwant\n%+v", packages, want)
	}
}

// A package dpkg only knows by name, never installed, has empty fields.
func TestEmptyFieldsAreLeftEmpty(t *testing.T) {
	packages, err := parsePackages([]byte("foo\t\t\tunknown ok not-installed\t\t\n"))
	if err != nil {
		t.Fatal(err)
	}

	want := []dpkgPackage{{Name: "foo", Status: "unknown ok not-installed"}}
	if !slices.Equal(packages, want) {
		t.Errorf("packages = %+v, want %+v", packages, want)
	}
}

func TestLineOfAnotherShapeStopsTheRun(t *testing.T) {
	_, err := parsePackages([]byte("bash\tamd64\t5.2.37-2+b9\tinstall ok installed\tbash\t5.2.37-2\nbash amd64\n"))

	if err == nil || !strings.Contains(err.Error(), "line 2") {
		t.Errorf("err = %v, want one naming line 2", err)
	}
}

func TestLineWithoutStatusStopsTheRun(t *testing.T) {
	_, err := parsePackages([]byte("bash\tamd64\t5.2.37-2+b9\t\tbash\t5.2.37-2\n"))

	if err == nil || !strings.Contains(err.Error(), "line 1") {
		t.Errorf("err = %v, want one naming line 1", err)
	}
}

// Every dpkg system has packages; none means dpkg-query read no database.
func TestNoPackageStopsTheRun(t *testing.T) {
	_, err := parsePackages(nil)

	if err == nil || !strings.Contains(err.Error(), "no package") {
		t.Errorf("err = %v, want one saying no package was reported", err)
	}
}
