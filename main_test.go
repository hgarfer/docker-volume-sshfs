package main

import (
	"crypto/md5"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/docker/go-plugins-helpers/volume"
)

func newTestDriver(t *testing.T) (*sshfsDriver, string) {
	t.Helper()
	root := t.TempDir()
	d, err := newSshfsDriver(root)
	if err != nil {
		t.Fatalf("newSshfsDriver: %v", err)
	}
	return d, root
}

func createVolume(t *testing.T, d *sshfsDriver, name string, opts map[string]string) {
	t.Helper()
	if err := d.Create(&volume.CreateRequest{Name: name, Options: opts}); err != nil {
		t.Fatalf("Create(%s): %v", name, err)
	}
}

func TestCreateRequiresSshcmd(t *testing.T) {
	d, _ := newTestDriver(t)
	err := d.Create(&volume.CreateRequest{Name: "v", Options: map[string]string{"password": "x"}})
	if err == nil {
		t.Fatal("expected error when sshcmd is missing")
	}
}

func TestCreateParsesOptions(t *testing.T) {
	d, root := newTestDriver(t)
	createVolume(t, d, "vol", map[string]string{
		"sshcmd":      "user@host:/data",
		"password":    "secret",
		"port":        "2222",
		"allow_other": "",
		"Ciphers":     "arcfour",
	})

	v, ok := d.volumes["vol"]
	if !ok {
		t.Fatal("volume not stored")
	}
	if v.Sshcmd != "user@host:/data" || v.Password != "secret" || v.Port != "2222" {
		t.Fatalf("unexpected volume fields: %+v", v)
	}
	wantOpts := map[string]bool{"allow_other": true, "Ciphers=arcfour": true}
	if len(v.Options) != len(wantOpts) {
		t.Fatalf("Options = %v, want keys %v", v.Options, wantOpts)
	}
	for _, o := range v.Options {
		if !wantOpts[o] {
			t.Errorf("unexpected option %q", o)
		}
	}
	wantMount := filepath.Join(root, "volumes", fmt.Sprintf("%x", md5.Sum([]byte("user@host:/data"))))
	if v.Mountpoint != wantMount {
		t.Errorf("Mountpoint = %s, want %s", v.Mountpoint, wantMount)
	}
}

func TestStateRoundTrip(t *testing.T) {
	d, root := newTestDriver(t)
	createVolume(t, d, "vol", map[string]string{"sshcmd": "user@host:/data", "port": "22"})

	reloaded, err := newSshfsDriver(root)
	if err != nil {
		t.Fatalf("reload driver: %v", err)
	}
	v, ok := reloaded.volumes["vol"]
	if !ok {
		t.Fatal("volume not restored from state")
	}
	if v.Sshcmd != "user@host:/data" || v.Port != "22" {
		t.Fatalf("restored volume = %+v", v)
	}
	resp, err := reloaded.Path(&volume.PathRequest{Name: "vol"})
	if err != nil {
		t.Fatalf("Path after reload: %v", err)
	}
	if resp.Mountpoint != v.Mountpoint {
		t.Errorf("Path = %s, want %s", resp.Mountpoint, v.Mountpoint)
	}
}

func TestPathGetList(t *testing.T) {
	d, _ := newTestDriver(t)

	if _, err := d.Path(&volume.PathRequest{Name: "missing"}); err == nil {
		t.Error("Path on missing volume: expected error")
	}
	if _, err := d.Get(&volume.GetRequest{Name: "missing"}); err == nil {
		t.Error("Get on missing volume: expected error")
	}
	if _, err := d.Mount(&volume.MountRequest{Name: "missing"}); err == nil {
		t.Error("Mount on missing volume: expected error")
	}
	if err := d.Unmount(&volume.UnmountRequest{Name: "missing"}); err == nil {
		t.Error("Unmount on missing volume: expected error")
	}

	createVolume(t, d, "a", map[string]string{"sshcmd": "u@h:/a"})
	createVolume(t, d, "b", map[string]string{"sshcmd": "u@h:/b"})

	get, err := d.Get(&volume.GetRequest{Name: "a"})
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if get.Volume.Name != "a" || get.Volume.Mountpoint == "" {
		t.Errorf("Get = %+v", get.Volume)
	}

	list, err := d.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(list.Volumes) != 2 {
		t.Errorf("List returned %d volumes, want 2", len(list.Volumes))
	}
}

func TestRemove(t *testing.T) {
	d, _ := newTestDriver(t)

	if err := d.Remove(&volume.RemoveRequest{Name: "missing"}); err == nil {
		t.Error("Remove on missing volume: expected error")
	}

	createVolume(t, d, "vol", map[string]string{"sshcmd": "u@h:/data"})
	d.volumes["vol"].connections = 1
	if err := d.Remove(&volume.RemoveRequest{Name: "vol"}); err == nil {
		t.Error("Remove on in-use volume: expected error")
	}

	d.volumes["vol"].connections = 0
	if err := d.Remove(&volume.RemoveRequest{Name: "vol"}); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	if _, ok := d.volumes["vol"]; ok {
		t.Error("volume still present after Remove")
	}
}

func TestCapabilities(t *testing.T) {
	d, _ := newTestDriver(t)
	if got := d.Capabilities().Capabilities.Scope; got != "local" {
		t.Errorf("Scope = %q, want %q", got, "local")
	}
}
