package secretbox

import (
	"bytes"
	"encoding/base64"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestEncryptDecryptAndFreshNonce(t *testing.T) {
	box, err := New(bytes.Repeat([]byte{7}, 32))
	if err != nil {
		t.Fatal(err)
	}
	plain := []byte(`{"username":"admin","password":"fixture-secret"}`)
	one, err := box.Encrypt(plain)
	if err != nil {
		t.Fatal(err)
	}
	two, err := box.Encrypt(plain)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(one, []byte("fixture-secret")) || bytes.Equal(one, two) {
		t.Fatal("ciphertext leaked plaintext or reused nonce")
	}
	got, err := box.Decrypt(one)
	if err != nil || !bytes.Equal(got, plain) {
		t.Fatalf("decrypt = %q, %v", got, err)
	}
	one[len(one)-1] ^= 0xff
	if _, err := box.Decrypt(one); err == nil {
		t.Fatal("tampered ciphertext accepted")
	}
}

func TestExplicitKeyFileLoadsAndMissingKeyFailsClosed(t *testing.T) {
	path := filepath.Join(t.TempDir(), "keys", "access-master.key")
	if _, err := Load(path, nil); err == nil {
		t.Fatal("missing master key did not fail closed")
	}
	if runtime.GOOS == "windows" {
		if err := CreateKeyFile(path); err == nil {
			t.Fatal("unverifiable Windows key file was allowed")
		}
		return
	}
	if err := CreateKeyFile(path); err != nil {
		t.Fatal(err)
	}
	if err := CreateKeyFile(path); err == nil {
		t.Fatal("master key overwrite was allowed")
	}
	first, err := Load(path, nil)
	if err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm()&0o077 != 0 {
		t.Fatalf("key file is not private: %v", info.Mode())
	}
	ciphertext, err := first.Encrypt([]byte("fixture"))
	if err != nil {
		t.Fatal(err)
	}
	second, err := Load(path, nil)
	if err != nil {
		t.Fatal(err)
	}
	plain, err := second.Decrypt(ciphertext)
	if err != nil || string(plain) != "fixture" {
		t.Fatalf("reload failed: %q %v", plain, err)
	}
	if err := os.Chmod(path, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path, nil); err == nil {
		t.Fatal("overly broad key permissions were accepted")
	}
}

func TestEnvironmentKeyWorksOnAllPlatforms(t *testing.T) {
	key := base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{9}, 32))
	box, err := Load("", func(name string) string {
		if name == "OPS_ACCESS_KEY" {
			return key
		}
		return ""
	})
	if err != nil {
		t.Fatal(err)
	}
	ciphertext, err := box.Encrypt([]byte("fixture"))
	if err != nil {
		t.Fatal(err)
	}
	plain, err := box.Decrypt(ciphertext)
	if err != nil || string(plain) != "fixture" {
		t.Fatalf("env key roundtrip = %q %v", plain, err)
	}
}
