package transfer

import (
	"errors"
	"strings"
	"testing"
)

func TestEncryptEnforcesPackageLimitsAndRoundTrips(t *testing.T) {
	passphrase := "correct-horse-battery"
	valid := Payload{SchemaVersion: SchemaVersion, Project: ProjectInfo{Name: "Round Trip", Code: "RT-1"}, Ranges: []RangePayload{{Key: "r1", Category: "network_device", CIDR: "10.0.0.1/32"}}}
	data, err := Encrypt(valid, passphrase)
	if err != nil { t.Fatal(err) }
	if strings.Contains(string(data), "Round Trip") || strings.Contains(string(data), "10.0.0.1") { t.Fatalf("envelope leaked payload plaintext: %s", data) }
	decoded, err := Decrypt(data, passphrase)
	if err != nil || decoded.Project.Name != "Round Trip" || len(decoded.Ranges) != 1 { t.Fatalf("roundtrip decoded=%+v err=%v", decoded, err) }
	if _, err := Decrypt(data, "wrong-passphrase"); err == nil { t.Fatal("wrong passphrase accepted") }
	tampered := append([]byte(nil), data...)
	tampered[len(tampered)-6] = tampered[len(tampered)-6] ^ 1
	if _, err := Decrypt(tampered, passphrase); err == nil { t.Fatal("tampered envelope accepted") }
	tooManyRanges := valid
	tooManyRanges.Ranges = make([]RangePayload, MaxRanges+1)
	if _, err := Encrypt(tooManyRanges, passphrase); !errors.Is(err, ErrPackageTooLarge) { t.Fatalf("too many ranges err=%v", err) }
	tooManyCredentials := valid
	tooManyCredentials.Credentials = make([]CredentialPayload, MaxCredentials+1)
	if _, err := Encrypt(tooManyCredentials, passphrase); !errors.Is(err, ErrPackageTooLarge) { t.Fatalf("too many credentials err=%v", err) }
	huge := valid
	huge.Credentials = []CredentialPayload{{Key: "c1", TypeID: "os", PublicFields: map[string]string{"pad": strings.Repeat("x", MaxPackageBytes)}}}
	if _, err := Encrypt(huge, passphrase); !errors.Is(err, ErrPackageTooLarge) { t.Fatalf("oversized package err=%v", err) }
}
