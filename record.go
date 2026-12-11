package main

import (
	"encoding/json"
	"io"
	"time"

	"github.com/zinrai/facts-record"
)

// collect returns the one record hostfacts-dpkg prints from what
// dpkg-query wrote. It takes that output rather than running dpkg-query, so
// that tests can give it a fixture.
func collect(version, root string, dpkgOutput []byte) (record.Record, error) {
	host, machineID, err := record.ReadIdentity(root)
	if err != nil {
		return record.Record{}, err
	}
	packages, err := parsePackages(dpkgOutput)
	if err != nil {
		return record.Record{}, err
	}
	return record.Record{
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

func printRecord(w io.Writer, r record.Record) error {
	enc := json.NewEncoder(w)
	// No HTML escaping: it would print "R&D" with the ampersand as a
	// \u escape, valid JSON that grep no longer finds.
	enc.SetEscapeHTML(false)
	return enc.Encode(r)
}
