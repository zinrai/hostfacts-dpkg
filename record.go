package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// record follows record.schema.json of hostfacts, so that this line can be
// concatenated with hostfacts' records and those of any other producer.
type record struct {
	Kind            string `json:"kind"`
	KindVersion     int    `json:"kind_version"`
	Host            string `json:"host"`
	MachineID       string `json:"machine_id"`
	GeneratedAt     string `json:"generated_at"`
	Producer        string `json:"producer"`
	ProducerVersion string `json:"producer_version"`
	Data            any    `json:"data"`
}

// collect returns the one record hostfacts-dpkg prints from what
// dpkg-query wrote. It takes that output rather than running dpkg-query, so
// that tests can give it a fixture.
func collect(version, root string, dpkgOutput []byte) (record, error) {
	host, machineID, err := readIdentity(root)
	if err != nil {
		return record{}, err
	}
	packages, err := parsePackages(dpkgOutput)
	if err != nil {
		return record{}, err
	}
	return record{
		Kind:            "dpkg",
		KindVersion:     1,
		Host:            host,
		MachineID:       machineID,
		GeneratedAt:     time.Now().UTC().Format(time.RFC3339),
		Producer:        "hostfacts-dpkg",
		ProducerVersion: version,
		Data:            &dpkgFacts{Packages: packages},
	}, nil
}

var machineIDPattern = regexp.MustCompile(`^[0-9a-f]{32}$`)

// readIdentity reads host and machine_id from where hostfacts reads them;
// any other source would keep the records from joining.
// Stop, not print, without either: once lines are concatenated a record
// could not be told from another host's.
func readIdentity(root string) (string, string, error) {
	b, err := os.ReadFile(filepath.Join(root, "proc/sys/kernel/hostname"))
	if err != nil {
		return "", "", err
	}
	host := strings.TrimSpace(string(b))
	if host == "" {
		return "", "", errors.New("hostname is empty")
	}
	path := filepath.Join(root, "etc/machine-id")
	b, err = os.ReadFile(path)
	if err != nil {
		return "", "", err
	}
	machineID := strings.TrimSpace(string(b))
	if !machineIDPattern.MatchString(machineID) {
		return "", "", fmt.Errorf("%s does not hold a machine ID (32 hex digits, see machine-id(5))", path)
	}
	return host, machineID, nil
}

func printRecord(w io.Writer, r record) error {
	enc := json.NewEncoder(w)
	// No HTML escaping: it would print "R&D" with the ampersand as a
	// \u escape, valid JSON that grep no longer finds.
	enc.SetEscapeHTML(false)
	return enc.Encode(r)
}
