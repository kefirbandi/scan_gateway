package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type naps2ProfileBackend struct {
	executable string
	profile    string
}

func newNaps2Profile(options map[string]any) (Backend, error) {
	exe, ok := options["executable"].(string)
	if !ok || exe == "" {
		return nil, fmt.Errorf("naps2_profile: 'executable' option required")
	}
	profile, ok := options["profile"].(string)
	if !ok || profile == "" {
		return nil, fmt.Errorf("naps2_profile: 'profile' option required")
	}
	return &naps2ProfileBackend{executable: exe, profile: profile}, nil
}

func (n *naps2ProfileBackend) Scan() ([]byte, error) {
	dir, err := os.MkdirTemp("", "scan-gateway-*")
	if err != nil {
		return nil, fmt.Errorf("tempdir: %w", err)
	}
	defer os.RemoveAll(dir)

	out := filepath.Join(dir, "scan.pdf")
	cmd := exec.Command(n.executable, "--profile", n.profile, "-o", out)
	combined, runErr := cmd.CombinedOutput()
	msg := strings.TrimSpace(string(combined))

	if runErr != nil {
		return nil, fmt.Errorf("naps2 failed: %v: %s", runErr, msg)
	}

	data, err := os.ReadFile(out)
	if err != nil {
		return nil, fmt.Errorf("scanning failed: %s", msg)
	}
	return data, nil
}
