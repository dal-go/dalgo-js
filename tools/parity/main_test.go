package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestReferenceResults(t *testing.T) {
	const root = "../../test/parity"
	var data dataset
	var expected struct{ Results map[string]any }
	load := func(path string, dst any) {
		t.Helper()
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if err = json.Unmarshal(b, dst); err != nil {
			t.Fatal(err)
		}
	}
	load(root+"/dataset.json", &data)
	load(root+"/expected.json", &expected)
	files, err := filepath.Glob(root + "/cases/*.json")
	if err != nil || len(files) == 0 {
		t.Fatalf("case files: %v, %v", files, err)
	}
	for _, file := range files {
		var cases caseFile
		load(file, &cases)
		for _, c := range cases.Cases {
			t.Run(c.Name, func(t *testing.T) {
				want, ok := expected.Results[c.Name]
				if !ok {
					t.Fatal("missing or duplicate reference case")
				}
				delete(expected.Results, c.Name)
				raw, err := json.Marshal(run(c, root, data))
				if err != nil {
					t.Fatal(err)
				}
				var got any
				if err := json.Unmarshal(raw, &got); err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(got, want) {
					t.Errorf("got %v, want %v", got, want)
				}
			})
		}
	}
	if len(expected.Results) != 0 {
		t.Errorf("%d stale reference cases", len(expected.Results))
	}
}

func TestInvalidDocument(t *testing.T) {
	dir := t.TempDir()
	c := caseDef{YAMLFile: "query.yaml", YAMLReplace: [][2]string{{"missing", "value"}}}
	if _, err := document(c, dir); err == nil {
		t.Fatal("accepted missing query")
	}
	if err := os.WriteFile(filepath.Join(dir, c.YAMLFile), []byte("limit: 1"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := document(c, dir); err == nil {
		t.Fatal("accepted missing replacement target")
	}
}
