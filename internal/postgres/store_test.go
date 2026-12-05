package postgres

import (
	"crypto/tls"
	"testing"
)

func TestValidateDatabaseHost(t *testing.T) {
	for _, test := range []struct {
		name, host string
		tlsConfig  *tls.Config
		localOnly  bool
		wantError  bool
	}{
		{name: "local", host: "127.0.0.1", localOnly: true},
		{name: "socket", host: "/var/run/postgresql", localOnly: true},
		{name: "remote plaintext", host: "db.example.org", wantError: true},
		{name: "remote unverified", host: "db.example.org", tlsConfig: &tls.Config{InsecureSkipVerify: true}, wantError: true},
		{name: "remote verified", host: "db.example.org", tlsConfig: &tls.Config{ServerName: "db.example.org"}},
		{name: "remote dev login", host: "db.example.org", tlsConfig: &tls.Config{ServerName: "db.example.org"}, localOnly: true, wantError: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			if err := validateDatabaseHost(test.host, test.tlsConfig, test.localOnly); (err != nil) != test.wantError {
				t.Fatalf("validateDatabaseHost() = %v; erro esperado: %t", err, test.wantError)
			}
		})
	}
}
