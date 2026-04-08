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
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/digitalocean/doctl"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// AnnotationOperation is optional metadata for commands; value "write" marks mutating operations.
const AnnotationOperation = "digitalocean.com/operation"

type capabilitiesJSON struct {
	SchemaVersion       string               `json:"schema_version"`
	DoctlVersion        string               `json:"doctl_version"`
	OutputSchemaVersion string               `json:"output_schema_version"`
	GeneratedAt         string               `json:"generated_at"`
	Source              string               `json:"source"`
	APISurface          []capabilitiesGroup  `json:"api_surface"`
	Commands            []capabilityEntry    `json:"commands"`
	SchemaURL           string               `json:"schema_url,omitempty"`
}

type capabilitiesGroup struct {
	ID     string   `json:"id"`
	Label  string   `json:"label"`
	Prefix []string `json:"prefix"`
}

type capabilityEntry struct {
	Path     []string `json:"path"`
	Usage    string   `json:"usage,omitempty"`
	Mutating bool     `json:"mutating"`
	Scopes   []string `json:"scopes,omitempty"`
}

// Capabilities creates the capabilities command for agent and human discovery.
func Capabilities() *Command {
	cmd := &Command{
		Command: &cobra.Command{
			Use:     "capabilities",
			Short:   "List commands and metadata for discovery and automation",
			Long:    "The `doctl capabilities` command prints a machine- or human-readable manifest of invocable subcommands, including optional mutating hints for agents and scripts.",
			GroupID: configureDoctlGroup,
			Run: func(cmd *cobra.Command, args []string) {
				syncDoitVersionFromBuildFlags()

				mutatingOnly, err := cmd.Flags().GetBool("mutating-only")
				checkErr(err)
				textFormat, err := cmd.Flags().GetString("format")
				checkErr(err)

				entries := collectCapabilityEntries(DoitCmd.Command)
				if mutatingOnly {
					entries = filterMutating(entries)
				}
				sort.Slice(entries, func(i, j int) bool {
					return strings.Join(entries[i].Path, " ") < strings.Join(entries[j].Path, " ")
				})

				if viper.GetString(doctl.ArgOutput) == "json" {
					out := capabilitiesJSON{
						SchemaVersion:       "doctl.capabilities.v1",
						DoctlVersion:        doctl.DoitVersion.String(),
						OutputSchemaVersion: "doctl.cli.v1",
						GeneratedAt:         time.Now().UTC().Format(time.RFC3339),
						Source:              "native",
						APISurface:          inferAPISurface(DoitCmd.Command),
						Commands:            entries,
						SchemaURL:           "https://github.com/digitalocean/doctl/blob/main/schemas/capabilities-v1.schema.json",
					}
					b, err := json.MarshalIndent(out, "", "  ")
					checkErr(err)
					fmt.Fprintln(Writer, string(b))
					return
				}

				if textFormat != "flat" && textFormat != "tree" {
					checkErr(fmt.Errorf("invalid --format %q (use flat or tree)", textFormat))
				}
				if textFormat == "tree" {
					printCapabilitiesTree(Writer, DoitCmd.Command, mutatingOnly, "")
					return
				}
				printCapabilitiesTable(entries)
			},
		},
	}

	AddBoolFlag(cmd, "mutating-only", "", false, "Only include commands classified as mutating")
	AddStringFlag(cmd, "format", "", "flat", "Text layout when not using json output: flat|tree")

	return cmd
}

func syncDoitVersionFromBuildFlags() {
	if doctl.Build != "" {
		doctl.DoitVersion.Build = doctl.Build
	}
	if doctl.Major != "" {
		i, _ := strconv.Atoi(doctl.Major)
		doctl.DoitVersion.Major = i
	}
	if doctl.Minor != "" {
		i, _ := strconv.Atoi(doctl.Minor)
		doctl.DoitVersion.Minor = i
	}
	if doctl.Patch != "" {
		i, _ := strconv.Atoi(doctl.Patch)
		doctl.DoitVersion.Patch = i
	}
	if doctl.Label != "" {
		doctl.DoitVersion.Label = doctl.Label
	}
}

func collectCapabilityEntries(root *cobra.Command) []capabilityEntry {
	var out []capabilityEntry
	var walk func(*cobra.Command, []string)
	walk = func(cmd *cobra.Command, prefix []string) {
		if cmd.Hidden {
			return
		}
		name := cmd.Name()
		var path []string
		if name == "doctl" && len(prefix) == 0 {
			path = prefix
		} else {
			path = append(prefix, name)
		}
		children := cmd.Commands()
		if len(children) == 0 {
			if isInvocable(cmd) {
				out = append(out, makeEntry(cmd, path))
			}
			return
		}
		for _, ch := range children {
			walk(ch, path)
		}
	}
	walk(root, nil)
	return out
}

func isInvocable(cmd *cobra.Command) bool {
	return cmd.Runnable()
}

func makeEntry(cmd *cobra.Command, path []string) capabilityEntry {
	usage := strings.TrimSpace(cmd.UseLine())
	if usage == "" {
		usage = strings.Join(path, " ")
	}
	mut := isMutatingCommand(cmd, path)
	var scopes []string
	if mut {
		scopes = []string{"read", "write"}
	} else {
		scopes = []string{"read"}
	}
	return capabilityEntry{
		Path:     append([]string(nil), path...),
		Usage:    usage,
		Mutating: mut,
		Scopes:   scopes,
	}
}

func isMutatingCommand(cmd *cobra.Command, path []string) bool {
	if cmd.Annotations != nil {
		if op, ok := cmd.Annotations[AnnotationOperation]; ok && strings.EqualFold(op, "write") {
			return true
		}
		if op, ok := cmd.Annotations[AnnotationOperation]; ok && strings.EqualFold(op, "read") {
			return false
		}
	}
	joined := strings.Join(path, " ") + " " + cmd.Use
	return mutatingNameHeuristic(joined)
}

var mutatingTokens = []string{
	"create", "delete", "destroy", "update", "import", "migrate", "rename",
	"resize", "rebuild", "snapshot", "enable-", "disable-", "assign", "attach",
	"detach", "revoke", "install", "uninstall", "add-", "remove-", "set-",
	"unset", "tag", "untag", "power-on", "power-off", "shutdown", "reboot",
	"reset", "purge", "transfer", "replace", "fork", "upgrade", "rollback",
	"cancel", "run", "execute", "trigger", "invite", "kick", "rotate",
}

func mutatingNameHeuristic(s string) bool {
	lower := strings.ToLower(s)
	for _, tok := range mutatingTokens {
		if strings.Contains(lower, tok) {
			return true
		}
	}
	return false
}

func filterMutating(entries []capabilityEntry) []capabilityEntry {
	var out []capabilityEntry
	for _, e := range entries {
		if e.Mutating {
			out = append(out, e)
		}
	}
	return out
}

func inferAPISurface(root *cobra.Command) []capabilitiesGroup {
	var groups []capabilitiesGroup
	for _, ch := range root.Commands() {
		if ch.Hidden {
			continue
		}
		id := ch.Name()
		prefix := []string{id}
		if id == "compute" {
			prefix = []string{"compute"}
		}
		groups = append(groups, capabilitiesGroup{
			ID:     id,
			Label:  humanizeGroupTitle(id),
			Prefix: prefix,
		})
	}
	sort.Slice(groups, func(i, j int) bool { return groups[i].ID < groups[j].ID })
	return groups
}

func humanizeGroupTitle(id string) string {
	if id == "" {
		return id
	}
	return strings.ToUpper(id[:1]) + id[1:]
}

func printCapabilitiesTable(entries []capabilityEntry) {
	fmt.Fprintf(Writer, "%-8s  %s\n", "MUTATING", "COMMAND")
	for _, e := range entries {
		m := "no"
		if e.Mutating {
			m = "yes"
		}
		fmt.Fprintf(Writer, "%-8s  %s\n", m, strings.Join(e.Path, " "))
	}
}

func printCapabilitiesTree(w io.Writer, cmd *cobra.Command, mutatingOnly bool, indent string) {
	if cmd.Hidden {
		return
	}
	name := cmd.Name()
	if name == "doctl" {
		for _, ch := range cmd.Commands() {
			printCapabilitiesTree(w, ch, mutatingOnly, "")
		}
		return
	}
	children := cmd.Commands()
	if len(children) == 0 {
		if !isInvocable(cmd) {
			return
		}
		path := strings.Fields(cmd.CommandPath())
		if len(path) > 0 && path[0] == "doctl" {
			path = path[1:]
		}
		ent := makeEntry(cmd, path)
		if mutatingOnly && !ent.Mutating {
			return
		}
		fmt.Fprintf(w, "%s%s\n", indent, cmd.Name())
		return
	}
	fmt.Fprintf(w, "%s%s\n", indent, name)
	nextIndent := indent + "  "
	for _, ch := range children {
		printCapabilitiesTree(w, ch, mutatingOnly, nextIndent)
	}
}
