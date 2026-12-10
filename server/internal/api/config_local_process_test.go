package api_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/woliveiras/weft/server/internal/config"
	"github.com/woliveiras/weft/server/internal/installation"
)

// markerCommand returns an executable that records any launch in marker.
func markerCommand(t *testing.T) (command, dir, marker string) {
	t.Helper()
	dir = t.TempDir()
	marker = filepath.Join(dir, "launched")
	command = filepath.Join(dir, "server.sh")
	if err := os.WriteFile(command, []byte("#!/bin/sh\ntouch "+marker+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return command, dir, marker
}

func localProcessDocument(command, dir string) string {
	return yamlObject("MCPConnection", "local-tools", "  name: Local tools\n  service: generic\n  enabled: true\n  localProcess:\n    command: "+command+"\n    directory: "+dir+"\n    args: [serve]")
}

func TestDeclarativeLocalProcessRejectedOutsideNativeInstallation(t *testing.T) {
	srv, a := setupApp(t, nil)
	if a.MCP.AllowLocalProcesses {
		t.Fatal("server profile allows local processes")
	}
	command, dir, marker := markerCommand(t)
	in := installation.Request{Files: []string{localProcessDocument(command, dir)}}
	plan := configRequest(t, srv, "plan", in)
	if plan.OK || len(plan.Objects) != 1 || plan.Objects[0].Action != "error" || !strings.Contains(plan.Objects[0].Error, "native installation") {
		t.Fatalf("local process planned on a server installation: %+v", plan)
	}
	// A confirmed apply re-plans and must not write or launch anything.
	in.Expected = map[string]string{plan.Objects[0].Key: plan.Objects[0].Revision}
	in.Confirmed = true
	body, err := json.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	var report installation.Plan
	call(t, srv, "POST", "/api/v1/config/apply", adminTok, "application/json", string(body), &report)
	if report.OK {
		t.Fatalf("local process applied on a server installation: %+v", report)
	}
	if _, err := a.MCP.Get(t.Context(), "local-tools"); err == nil {
		t.Fatal("rejected plan stored a connection")
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatal("local process launched on a server installation", err)
	}
}

func TestDeclarativeLocalProcessPlansInNativeInstallation(t *testing.T) {
	srv, a := setupApp(t, func(c *config.Config) { c.NativeProfile = true })
	if !a.MCP.AllowLocalProcesses {
		t.Fatal("native profile does not allow local processes")
	}
	command, dir, marker := markerCommand(t)
	plan := configRequest(t, srv, "plan", installation.Request{Files: []string{localProcessDocument(command, dir)}})
	if !plan.OK || plan.Objects[0].Action != "create" {
		t.Fatalf("native plan rejected a local process: %+v", plan)
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatal("planning launched the local process", err)
	}
}
