package attachments

import (
	"github.com/alexchangmy/anvil/database/migrate"
	"testing"
	"time"
)

// Generated with the matching migrate.New canonical definition encoder.
var attachmentMigrationChecksums = []string{
	"099ab1b9257adb9860b12096f66f94845b706c22063166c0511f1ba7c7b19332",
	"39cd28daf818bac4408a637c4201644929c9b7e35d8e0054b7b84ef3f6e1ac40",
	"471740059650262218828a797e6e53a7c4a66d3155885302a0ada4f155474884",
}

func TestAttachmentMigrationHistoryPins(t *testing.T) {
	definitions := Migrations()
	registry, err := migrate.New(definitions...)
	if err != nil {
		t.Fatal(err)
	}
	entries := registry.Entries()
	if len(entries) != len(attachmentMigrationChecksums) {
		t.Fatal("migration history changed")
	}
	var history []migrate.Applied
	for i, entry := range entries {
		if entry.Checksum.String() != attachmentMigrationChecksums[i] {
			t.Fatal("migration checksum changed", entry.Key.ID, entry.Checksum.String())
		}
		if len(definitions[i].Down) != 0 {
			t.Fatal("unsafe automatic size downgrade supplied")
		}
		if i < 2 {
			history = append(history, migrate.Applied{Key: entry.Key, Version: entry.Version, Checksum: entry.Checksum, Batch: 1, AppliedAt: time.Now()})
		}
	}
	report, err := registry.Inspect(history)
	if err != nil || report.Check() != nil {
		t.Fatal("historical database no longer upgrades", err)
	}
	definitions[2].SQL[0] = "SELECT 1"
	if Migrations()[2].SQL[0] == "SELECT 1" {
		t.Fatal("mutable migration definitions escaped")
	}
}
