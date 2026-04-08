/*
Copyright 2018 The Doctl Authors All rights reserved.
Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at
    http://www.apache.org/licenses/LICENSE-2.0
Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package commands

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func TestMutatingNameHeuristic(t *testing.T) {
	tests := []struct {
		in   string
		want bool
	}{
		{"compute droplet create", true},
		{"compute droplet list", false},
		{"compute droplet delete", true},
		{"kubernetes cluster upgrade", true},
		{"account get", false},
	}
	for _, tt := range tests {
		if got := mutatingNameHeuristic(tt.in); got != tt.want {
			t.Errorf("mutatingNameHeuristic(%q) = %v, want %v", tt.in, got, tt.want)
		}
	}
}

func TestAnnotationOperationOverridesHeuristic(t *testing.T) {
	cmd := &cobra.Command{Use: "list something"}
	cmd.Annotations = map[string]string{AnnotationOperation: "write"}
	path := []string{"x", "y"}
	if !isMutatingCommand(cmd, path) {
		t.Fatal("expected write annotation to force mutating")
	}
	cmd.Annotations[AnnotationOperation] = "read"
	if isMutatingCommand(cmd, path) {
		t.Fatal("expected read annotation to force non-mutating")
	}
}

func TestCollectCapabilityEntries_SmallTree(t *testing.T) {
	root := &cobra.Command{Use: "doctl"}
	alpha := &cobra.Command{Use: "alpha", Run: func(*cobra.Command, []string) {}}
	beta := &cobra.Command{Use: "beta"}
	betaCreate := &cobra.Command{Use: "create", Run: func(*cobra.Command, []string) {}}
	beta.AddCommand(betaCreate)
	root.AddCommand(alpha)
	root.AddCommand(beta)

	entries := collectCapabilityEntries(root)
	if len(entries) != 2 {
		t.Fatalf("want 2 entries, got %d", len(entries))
	}
	var paths [][]string
	for _, e := range entries {
		paths = append(paths, e.Path)
	}
	if !containsPath(paths, []string{"alpha"}) || !containsPath(paths, []string{"beta", "create"}) {
		t.Fatalf("unexpected paths: %#v", paths)
	}
}

func containsPath(paths [][]string, want []string) bool {
	for _, p := range paths {
		if strings.Join(p, " ") == strings.Join(want, " ") {
			return true
		}
	}
	return false
}

func TestCapabilitiesJSONShape(t *testing.T) {
	syncDoitVersionFromBuildFlags()
	root := &cobra.Command{Use: "doctl"}
	root.AddCommand(&cobra.Command{Use: "hello", Run: func(*cobra.Command, []string) {}})

	entries := collectCapabilityEntries(root)
	out := capabilitiesJSON{
		SchemaVersion:       "doctl.capabilities.v1",
		DoctlVersion:        "0.0.0",
		OutputSchemaVersion: "doctl.cli.v1",
		GeneratedAt:         "2006-01-02T15:04:05Z",
		Source:              "native",
		APISurface:          inferAPISurface(root),
		Commands:            entries,
	}
	b, err := json.Marshal(out)
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]any
	if err := json.Unmarshal(b, &raw); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"schema_version", "doctl_version", "commands"} {
		if _, ok := raw[k]; !ok {
			t.Errorf("missing key %q", k)
		}
	}
}
