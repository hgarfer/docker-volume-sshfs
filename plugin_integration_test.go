//go:build integration

package main

import (
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

const (
	testPlugin = "hgarfer/sshfs:test"
	testVolume = "sshvolume"
	sshdName   = "sshfs-test-sshd"
)

func run(t *testing.T, name string, args ...string) string {
	t.Helper()
	out, err := exec.Command(name, args...).CombinedOutput()
	if err != nil {
		t.Fatalf("%s %v: %v\n%s", name, args, err, out)
	}
	return string(out)
}

func runEnv(t *testing.T, env []string, name string, args ...string) string {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Env = append(os.Environ(), env...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%s %v: %v\n%s", name, args, err, out)
	}
	return string(out)
}

func cleanupVolume(t *testing.T) {
	exec.Command("docker", "volume", "rm", "-f", testVolume).CombinedOutput()
}

func writeAndRead(t *testing.T, extraRunArgs ...string) {
	t.Helper()
	writeArgs := append([]string{"run", "--rm", "-v", testVolume + ":/write"}, extraRunArgs...)
	writeArgs = append(writeArgs, "busybox", "sh", "-c", "echo hello > /write/world")
	run(t, "docker", writeArgs...)

	readArgs := append([]string{"run", "--rm", "-v", testVolume + ":/read"}, extraRunArgs...)
	readArgs = append(readArgs, "busybox", "grep", "-Fxq", "hello", "/read/world")
	run(t, "docker", readArgs...)
}

func createTestVolume(t *testing.T, opts ...string) {
	t.Helper()
	args := append([]string{"volume", "create", "-d", testPlugin, "-o", "sshcmd=root@localhost:/"}, opts...)
	args = append(args, testVolume)
	run(t, "docker", args...)
	t.Cleanup(func() { cleanupVolume(t) })
}

func pluginSet(t *testing.T, setting string) {
	t.Helper()
	run(t, "docker", "plugin", "disable", testPlugin)
	run(t, "docker", "plugin", "set", testPlugin, setting)
	run(t, "docker", "plugin", "enable", testPlugin)
}

// TestIntegrationPlugin ports the former .travis/integration.sh scenarios.
// Run with: go test -tags=integration -run TestIntegrationPlugin ./...
func TestIntegrationPlugin(t *testing.T) {
	if _, err := exec.LookPath("docker"); err != nil {
		t.Skip("docker CLI not available")
	}

	// Build and enable the plugin, start the test sshd container.
	run(t, "docker", "pull", "busybox")
	run(t, "docker", "build", "-t", "sshfs-test-sshd", "testdata/ssh")
	runEnv(t, []string{"PLUGIN_TAG=test"}, "make")
	run(t, "docker", "plugin", "enable", testPlugin)
	run(t, "docker", "run", "-d", "--name", sshdName, "-p", "2222:22", "sshfs-test-sshd")

	t.Cleanup(func() {
		cleanupVolume(t)
		exec.Command("docker", "rm", "-fv", sshdName).CombinedOutput()
		exec.Command("docker", "plugin", "disable", testPlugin).CombinedOutput()
		exec.Command("docker", "plugin", "rm", "-f", testPlugin).CombinedOutput()
	})

	deadline := time.Now().Add(30 * time.Second)
	for {
		conn, err := net.DialTimeout("tcp", "localhost:2222", time.Second)
		if err == nil {
			conn.Close()
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("sshd on localhost:2222 never came up: %v", err)
		}
		time.Sleep(time.Second)
	}

	t.Run("password", func(t *testing.T) {
		createTestVolume(t, "-o", "port=2222", "-o", "password=root")
		writeAndRead(t)
	})

	t.Run("allow_other", func(t *testing.T) {
		createTestVolume(t, "-o", "allow_other", "-o", "port=2222", "-o", "password=root")
		writeAndRead(t, "-u", "nobody")
	})

	t.Run("custom_options", func(t *testing.T) {
		createTestVolume(t, "-o", "Ciphers=aes128-ctr", "-o", "Compression=no", "-o", "port=2222", "-o", "password=root")
		writeAndRead(t)
	})

	t.Run("state_source", func(t *testing.T) {
		pluginSet(t, "state.source=/tmp")
		createTestVolume(t, "-o", "Ciphers=aes128-ctr", "-o", "Compression=no", "-o", "port=2222", "-o", "password=root")
		writeAndRead(t)
	})

	t.Run("ssh_key", func(t *testing.T) {
		// Mount a copy: the plugin's ssh client writes known_hosts into
		// sshkey.source, which must not pollute the repo fixtures.
		sshDir := t.TempDir()
		for _, name := range []string{"id_ed25519", "id_ed25519.pub"} {
			key, err := os.ReadFile(filepath.Join("testdata", "ssh", name))
			if err != nil {
				t.Fatalf("read fixture %s: %v", name, err)
			}
			mode := os.FileMode(0o644)
			if name == "id_ed25519" {
				mode = 0o600
			}
			if err := os.WriteFile(filepath.Join(sshDir, name), key, mode); err != nil {
				t.Fatalf("copy fixture %s: %v", name, err)
			}
		}
		pluginSet(t, fmt.Sprintf("sshkey.source=%s", sshDir))
		createTestVolume(t, "-o", "port=2222")
		writeAndRead(t)
	})
}
