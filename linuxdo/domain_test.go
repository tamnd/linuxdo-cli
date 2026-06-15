package linuxdo_test

import (
	"testing"

	"github.com/tamnd/any-cli/kit"
	"github.com/tamnd/linuxdo-cli/linuxdo"
)

func TestDomainInfo(t *testing.T) {
	d := linuxdo.Domain{}
	info := d.Info()

	if info.Scheme != "linuxdo" {
		t.Errorf("scheme = %q, want linuxdo", info.Scheme)
	}
	if len(info.Hosts) == 0 || info.Hosts[0] != "linux.do" {
		t.Errorf("hosts = %v, want [linux.do]", info.Hosts)
	}
	if info.Identity.Binary != "linuxdo" {
		t.Errorf("binary = %q, want linuxdo", info.Identity.Binary)
	}
	if info.Identity.Short == "" {
		t.Error("short description is empty")
	}
}

func TestDomainRegistered(t *testing.T) {
	found := false
	for _, s := range kit.Domains() {
		if s == "linuxdo" {
			found = true
			break
		}
	}
	if !found {
		t.Error("linuxdo domain not found in kit.Domains()")
	}
}

func TestDomainLookup(t *testing.T) {
	d, ok := kit.Lookup("linuxdo")
	if !ok {
		t.Fatal("kit.Lookup(linuxdo) returned false")
	}
	if d == nil {
		t.Fatal("kit.Lookup(linuxdo) returned nil domain")
	}
	info := d.Info()
	if info.Scheme != "linuxdo" {
		t.Errorf("scheme = %q, want linuxdo", info.Scheme)
	}
}
