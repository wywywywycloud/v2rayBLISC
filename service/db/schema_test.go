package db

import (
	"database/sql"
	"testing"

	"github.com/v2rayA/v2rayA/conf"
)

func TestOpenWrtMigrationPreservesSettings(t *testing.T) {
	database, err := sql.Open(sqliteDriverName, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	database.SetMaxOpenConns(1)
	if err := InitSchema(database); err != nil {
		t.Fatal(err)
	}
	old := conf.Distribution
	t.Cleanup(func() { conf.Distribution = old })
	conf.Distribution = "blisc-openwrt"
	for _, saved := range []string{
		`{"routeOnly":false,"autoRestartCore":false,"forwardKillSwitch":true,"sendHWID":false,"custom":"saved"}`,
		`{"routeOnly":true,"autoRestartCore":true,"forwardKillSwitch":false,"sendHWID":true}`,
		`{"transparentType":"redirect"}`,
	} {
		if _, err := database.Exec("INSERT OR REPLACE INTO system_config VALUES ('system:setting', ?)", saved); err != nil {
			t.Fatal(err)
		}
		if err := MigrateSchema(database); err != nil {
			t.Fatal(err)
		}
		var got string
		if err := database.QueryRow("SELECT value FROM system_config WHERE key='system:setting'").Scan(&got); err != nil {
			t.Fatal(err)
		}
		if got != saved {
			t.Fatalf("migration changed settings from %s to %s", saved, got)
		}
	}
}

func TestInitSchemaLeavesLegacyOutboundTablesUnmanaged(t *testing.T) {
	database, err := sql.Open(sqliteDriverName, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	database.SetMaxOpenConns(1)

	if err := InitSchema(database); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"outbound_connections", "outbound_settings"} {
		if tableExists(t, database, name) {
			t.Fatalf("fresh schema created legacy table %s", name)
		}
	}

	if _, err := database.Exec(`
		CREATE TABLE outbound_connections (id INTEGER PRIMARY KEY);
		CREATE TABLE outbound_settings (outbound_name TEXT PRIMARY KEY);
	`); err != nil {
		t.Fatal(err)
	}
	if err := InitSchema(database); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"outbound_connections", "outbound_settings"} {
		if !tableExists(t, database, name) {
			t.Fatalf("schema initialization dropped legacy table %s", name)
		}
	}
}

func tableExists(t *testing.T, database *sql.DB, name string) bool {
	t.Helper()
	var count int
	if err := database.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = ?", name).Scan(&count); err != nil {
		t.Fatal(err)
	}
	return count != 0
}

func TestInstallationHWIDSurvivesSubscriptionRemoval(t *testing.T) {
	database, err := sql.Open(sqliteDriverName, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	database.SetMaxOpenConns(1)
	if err := InitSchema(database); err != nil {
		t.Fatal(err)
	}
	if _, err := database.Exec(`INSERT INTO subscriptions (hwid, send_hwid, sort) VALUES
		('aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', 0, 0),
		('bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb', 1, 2),
		('cccccccccccccccccccccccccccccccc', 1, 1)`); err != nil {
		t.Fatal(err)
	}
	check := func() {
		t.Helper()
		if err := MigrateSchema(database); err != nil {
			t.Fatal(err)
		}
		var id string
		if err := database.QueryRow(`SELECT json_extract(value, '$') FROM system_config WHERE key='device:hwid'`).Scan(&id); err != nil || id != "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb" {
			t.Fatalf("installation HWID = %q, %v", id, err)
		}
		var mismatches int
		if err := database.QueryRow("SELECT count(*) FROM subscriptions WHERE hwid <> ?", id).Scan(&mismatches); err != nil || mismatches != 0 {
			t.Fatalf("inconsistent rollback identifiers: %d, %v", mismatches, err)
		}
	}
	check()
	if _, err := database.Exec("DELETE FROM subscriptions"); err != nil {
		t.Fatal(err)
	}
	check()
	if _, err := database.Exec("INSERT INTO subscriptions DEFAULT VALUES"); err != nil {
		t.Fatal(err)
	}
	check()
}

func TestMigrateSubscriptionNodeDNSAndHWID(t *testing.T) {
	database, err := sql.Open(sqliteDriverName, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	database.SetMaxOpenConns(1)
	if _, err := database.Exec(`CREATE TABLE system_config (key TEXT PRIMARY KEY, value TEXT NOT NULL);
		CREATE TABLE subscriptions (address TEXT, remarks TEXT, auto_select INTEGER);
		INSERT INTO subscriptions VALUES ('https://example.test/sub', 'old', 0);`); err != nil {
		t.Fatal(err)
	}
	if err := MigrateSchema(database); err != nil {
		t.Fatal(err)
	}
	var id, persisted string
	var shared bool
	if err := database.QueryRow("SELECT hwid, send_hwid FROM subscriptions").Scan(&id, &shared); err != nil || len(id) != 32 || shared {
		t.Fatalf("existing subscription must get a random ID with sharing off: %v", err)
	}
	var value string
	if err := database.QueryRow("SELECT node_dns FROM subscriptions").Scan(&value); err != nil || value != "auto" {
		t.Fatalf("migrated node DNS = %q, %v", value, err)
	}
	if _, err := database.Exec("UPDATE subscriptions SET node_dns = 'tls://1.1.1.1:853'"); err != nil {
		t.Fatal(err)
	}
	if err := MigrateSchema(database); err != nil {
		t.Fatal(err)
	}
	if err := database.QueryRow("SELECT hwid FROM subscriptions").Scan(&persisted); err != nil || persisted != id {
		t.Fatalf("migration changed the subscription identifier: %v", err)
	}
	if err := database.QueryRow("SELECT node_dns FROM subscriptions").Scan(&value); err != nil || value != "tls://1.1.1.1:853" {
		t.Fatalf("second migration overwrote node DNS = %q, %v", value, err)
	}
}
