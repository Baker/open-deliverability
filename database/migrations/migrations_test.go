package migrations

import (
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

func migrationSerial(name string) int {
	const prefix = "0001_01_01_"
	if !strings.HasPrefix(name, prefix) {
		return -1
	}
	rest := strings.TrimPrefix(name, prefix)
	i := strings.IndexByte(rest, '_')
	if i < 0 {
		return -1
	}
	n, err := strconv.Atoi(rest[:i])
	if err != nil {
		return -1
	}
	return n
}

func TestMigrationRegistryUniqueOrdered(t *testing.T) {
	seenName := map[string]bool{}
	seenSerial := map[int]string{}
	var serials []int

	for _, m := range All {
		if m.Name == "" {
			t.Fatal("migration with empty name")
		}
		if seenName[m.Name] {
			t.Fatalf("duplicate migration name %q", m.Name)
		}
		seenName[m.Name] = true

		serial := migrationSerial(m.Name)
		if serial < 0 {
			t.Fatalf("unexpected migration name %q", m.Name)
		}
		if prev, ok := seenSerial[serial]; ok {
			t.Fatalf("duplicate migration number %06d: %q and %q", serial, prev, m.Name)
		}
		seenSerial[serial] = m.Name
		serials = append(serials, serial)
	}

	if !sort.IntsAreSorted(serials) {
		t.Fatalf("migrations not ordered by number: %v", serials)
	}

	const (
		domainDNS = "0001_01_01_000028_create_domain_dns_health_table"
		ipReverse = "0001_01_01_000030_create_ip_reverse_dns_table"
	)
	if seenSerial[28] != domainDNS {
		t.Fatalf("000028 = %q, want %q (#39 domain DNS health)", seenSerial[28], domainDNS)
	}
	if seenSerial[30] != ipReverse {
		t.Fatalf("000030 = %q, want %q (M4 ip reverse DNS)", seenSerial[30], ipReverse)
	}
	if name, ok := seenSerial[29]; ok {
		t.Fatalf("000029 is reserved for another builder, got %q", name)
	}
	if strings.Contains(seenSerial[28], "ip_reverse") {
		t.Fatal("M4 must not register ip_reverse_dns as 000028")
	}
}

func TestMigrationFilesMatchRegistry(t *testing.T) {
	for _, m := range All {
		path := filepath.Join(m.Name + ".go")
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("registered migration %q missing file %q: %v", m.Name, path, err)
		}
	}
}
