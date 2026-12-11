package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/zinrai/facts-record"
)

const (
	// The record conforms to record.Schema, the form every producer
	// prints, and to dpkgSchema, what hostfacts-dpkg decides of it.
	dpkgSchema = "hostfacts-dpkg.schema.json"

	fakeMachineID = "0123456789abcdef0123456789abcdef"
)

func TestRecordConformsToBothSchemas(t *testing.T) {
	r := mustCollect(t, fakeHost(t))

	if err := validate(t, "record.schema.json", record.Schema, r); err != nil {
		t.Errorf("record.schema.json: %#v", err)
	}
	if err := validate(t, dpkgSchema, mustReadFile(t, dpkgSchema), r); err != nil {
		t.Errorf("%s: %#v", dpkgSchema, err)
	}
}

// host and machine_id must be what every producer prints for the same
// host, those facts-record reads, or the records would not join.
func TestRecordCarriesTheIdentityFactsRecordReads(t *testing.T) {
	r := mustCollect(t, fakeHost(t))

	if r.Host != "node01" || r.MachineID != fakeMachineID {
		t.Errorf("identity = %q %q, want node01 %s", r.Host, r.MachineID, fakeMachineID)
	}
	if _, err := time.Parse(time.RFC3339, r.GeneratedAt); err != nil {
		t.Errorf("generated_at: %v", err)
	}
}

// Closed objects make the schema check catch a field the code prints but
// the schema does not define.
func TestEveryObjectInDpkgSchemaIsClosed(t *testing.T) {
	for _, path := range openObjects(mustReadSchema(t, dpkgSchema), dpkgSchema+"#") {
		t.Errorf("%s defines properties but does not set additionalProperties to false", path)
	}
}

func TestRecordIsPrintedOnOneLineAsWritten(t *testing.T) {
	r := record.Record{Kind: "dpkg", Data: map[string]string{"source": "R&D <lab>"}}

	var out bytes.Buffer
	if err := printRecord(&out, r); err != nil {
		t.Fatal(err)
	}
	if bytes.Count(out.Bytes(), []byte("\n")) != 1 || !bytes.Contains(out.Bytes(), []byte("R&D <lab>")) {
		t.Errorf("output = %q, want one line with R&D <lab> unescaped", out.String())
	}
}

func mustCollect(t *testing.T, root string) record.Record {
	t.Helper()
	r, err := collect("v0.0.0-test", root, []byte(dpkgOutput))
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// validate returns a *jsonschema.ValidationError; format it with %#v to see
// every failing location, not only the root.
func validate(t *testing.T, name string, schemaJSON []byte, r record.Record) error {
	t.Helper()
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(schemaJSON))
	if err != nil {
		t.Fatal(err)
	}
	c := jsonschema.NewCompiler()
	c.AssertFormat()
	if err := c.AddResource(name, doc); err != nil {
		t.Fatal(err)
	}
	schema, err := c.Compile(name)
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
	var schema map[string]any
	if err := json.Unmarshal(mustReadFile(t, file), &schema); err != nil {
		t.Fatal(err)
	}
	return schema
}

func mustReadFile(t *testing.T, file string) []byte {
	t.Helper()
	b, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// openObjects returns the JSON pointers of schemas that define properties
// without closing the object. The top level of dpkgSchema is left out: it
// only narrows properties of the record, whose form is record.Schema's
// to say; data is what this schema closes.
func openObjects(node any, path string) []string {
	var open []string
	switch n := node.(type) {
	case map[string]any:
		top := !strings.Contains(path, "/")
		if _, ok := n["properties"]; ok && n["additionalProperties"] != false && !top {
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
