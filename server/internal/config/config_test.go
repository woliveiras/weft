package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOAuthPublicURLSetting(t *testing.T) {
	c := Default()
	if c.Server.PublicURL != "http://localhost:8080" {
		t.Fatal(c.Server.PublicURL)
	}
	t.Setenv("WEFT_PUBLIC_URL", "https://weft.example")
	applyEnv(c)
	if c.Server.PublicURL != "https://weft.example" {
		t.Fatal(c.Server.PublicURL)
	}
}

func TestKubernetesImageSelectsInstallation(t *testing.T) {
	c := Default()
	if c.Isolation.Kubernetes != nil {
		t.Fatal("unexpected Kubernetes profile")
	}
	t.Setenv("WEFT_KUBERNETES_SANDBOX_IMAGE", "installed/sandbox:v1")
	applyEnv(c)
	if c.Isolation.Kubernetes == nil || c.Isolation.Kubernetes.Image != "installed/sandbox:v1" {
		t.Fatal(c.Isolation)
	}
}

func TestNativeProfileCannotBeSetByFileOrEnvironment(t *testing.T) {
	path := filepath.Join(t.TempDir(), "weft.yaml")
	if err := os.WriteFile(path, []byte("nativeProfile: true\nNativeProfile: true\nnative_profile: true\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("WEFT_ADMIN_TOKEN", "synthetic-config-test-token")
	for _, key := range []string{"WEFT_NATIVE_PROFILE", "WEFT_NATIVEPROFILE", "WEFT_LOCAL"} {
		t.Setenv(key, "true")
	}
	c, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if c.NativeProfile {
		t.Fatal("configuration file or environment enabled the native profile")
	}
	raw, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	var back Config
	if err := json.Unmarshal([]byte(strings.Replace(string(raw), "{", `{"NativeProfile":true,"nativeProfile":true,`, 1)), &back); err != nil {
		t.Fatal(err)
	}
	if back.NativeProfile {
		t.Fatal("JSON enabled the native profile")
	}
}
