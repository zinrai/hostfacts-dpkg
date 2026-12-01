package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

const (
	// Every producer's records conform to recordSchema, a copy of
	// hostfacts'; dpkgSchema narrows it to what hostfacts-dpkg prints.
	recordSchema = "record.schema.json"
	dpkgSchema   = "hostfacts-dpkg.schema.json"

	fakeMachineID = "0123456789abcdef0123456789abcdef"
)

func TestRecordConformsToBothSchemas(t *testing.T) {
	r := mustCollect(t, fakeHost(t))

	for _, schema := range []string{recordSchema, dpkgSchema} {
		if err := validate(t, schema, r); err != nil {
			t.Errorf("%s: %#v", schema, err)
		}
	}
}

// host and machine_id must be what hostfacts prints for the same host, or
// the records would not join.
func TestRecordCarriesTheIdentityHostfactsReads(t *testing.T) {
	r := mustCollect(t, fakeHost(t))

	if r.Host != "node01" || r.MachineID != fakeMachineID {
		t.Errorf("identity = %q %q, want node01 %s", r.Host, r.MachineID, fakeMachineID)
	}
	if _, err := time.Parse(time.RFC3339, r.GeneratedAt); err != nil {
		t.Errorf("generated_at: %v", err)
	}
}

func TestEmptyHostnameStopsTheRun(t *testing.T) {
	root := fakeHost(t)
	writeFile(t, filepath.Join(root, "proc/sys/kernel/hostname"), "\n")

	_, err := collect("v0.0.0-test", root, []byte(dpkgOutput))

	if err == nil || !strings.Contains(err.Error(), "hostname is empty") {
		t.Errorf("err = %v, want one saying the hostname is empty", err)
	}
}

// "uninitialized" is what systemd leaves in the file until first boot ends.
func TestMachineIDThatIsNotOneStopsTheRun(t *testing.T) {
	root := fakeHost(t)
	writeFile(t, filepath.Join(root, "etc/machine-id"), "uninitialized\n")

	_, err := collect("v0.0.0-test", root, []byte(dpkgOutput))

	if err == nil || !strings.Contains(err.Error(), "does not hold a machine ID") {
		t.Errorf("err = %v, want one naming etc/machine-id", err)
	}
}

// dpkgSchema carries its own copy of the record form so that a validator
// needs no second file; the copy must not drift from recordSchema.
func TestDpkgSchemaCarriesTheRecordSchemaUnchanged(t *testing.T) {
	want := mustReadSchema(t, recordSchema)
	delete(want, "$schema")
	got := mustReadSchema(t, dpkgSchema)["$defs"].(map[string]any)["record"]

	if !reflect.DeepEqual(got, want) {
		t.Errorf("$defs/record of %s differs from %s", dpkgSchema, recordSchema)
	}
}

// Closed objects make the schema check catch a field the code prints but
// the schema does not define.
func TestEveryObjectInBothSchemasIsClosed(t *testing.T) {
	for _, file := range []string{recordSchema, dpkgSchema} {
		for _, path := range openObjects(mustReadSchema(t, file), file+"#") {
			t.Errorf("%s defines properties but does not set additionalProperties to false", path)
		}
	}
}

func TestRecordIsPrintedOnOneLineAsWritten(t *testing.T) {
	r := record{Kind: "dpkg", Data: map[string]string{"source": "R&D <lab>"}}

	var out bytes.Buffer
	if err := printRecord(&out, r); err != nil {
		t.Fatal(err)
	}
	if bytes.Count(out.Bytes(), []byte("\n")) != 1 || !bytes.Contains(out.Bytes(), []byte("R&D <lab>")) {
		t.Errorf("output = %q, want one line with R&D <lab> unescaped", out.String())
	}
}

func mustCollect(t *testing.T, root string) record {
	t.Helper()
	r, err := collect("v0.0.0-test", root, []byte(dpkgOutput))
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// validate returns a *jsonschema.ValidationError; format it with %#v to see
// every failing location, not only the root.
func validate(t *testing.T, schemaFile string, r record) error {
	t.Helper()
	c := jsonschema.NewCompiler()
	c.AssertFormat()
	schema, err := c.Compile(schemaFile)
	if err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	instance, err := jsonschema.UnmarshalJSON(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	return schema.Validate(instance)
}

func mustReadSchema(t *testing.T, file string) map[string]any {
	t.Helper()
	b, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var schema map[string]any
	if err := json.Unmarshal(b, &schema); err != nil {
		t.Fatal(err)
	}
	return schema
}

// openObjects returns the JSON pointers of schemas that define properties
// without closing the object. The top level of dpkgSchema is left out: it
// only narrows properties of the closed record it refers to.
func openObjects(node any, path string) []string {
	var open []string
	switch n := node.(type) {
	case map[string]any:
		_, narrowing := n["$ref"]
		if _, ok := n["properties"]; ok && n["additionalProperties"] != false && !narrowing {
			open = append(open, path)
		}
		for k, v := range n {
			open = append(open, openObjects(v, path+"/"+k)...)
		}
	case []any:
		for i, v := range n {
			open = append(open, openObjects(v, fmt.Sprintf("%s/%d", path, i))...)
		}
	}
	return open
}

// fakeHost returns a root holding the files hostfacts-dpkg reads itself:
// those that give the host's identity.
func fakeHost(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "proc/sys/kernel/hostname"), "node01\n")
	writeFile(t, filepath.Join(root, "etc/machine-id"), fakeMachineID+"\n")
	return root
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
