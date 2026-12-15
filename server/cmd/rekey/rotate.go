// Command rekey re-encrypts stored secrets with the current master key.
//
// It is the second step of a key rotation: set PAYLIX_MASTER_KEY to the new key
// and PAYLIX_MASTER_KEY_PREVIOUS to the old one, restart the API, run this
// command, then remove PAYLIX_MASTER_KEY_PREVIOUS. Running it twice is safe:
// rows already under the current key are only checked, not rewritten.
package main

import (
	"context"
	"fmt"
	"log"

	"paylix/server/internal/config"
	"paylix/server/internal/crypto"
	"paylix/server/internal/store"
)

// RotationTable describes one encrypted column and the AAD context it was
// encrypted under. AAD is not optional: AES-GCM fails to open a value when the
// context differs, so each table must hand back exactly the bytes it used.
type RotationTable struct {
	Name string
	// Query returns id, guard, ciphertext. guard is the extra column the update
	// must still match: merchant_id for a message, an empty string otherwise.
	Query  string
	Update string
	AAD    func(guard string) []byte
}

// RotationTables is the complete list of encrypted columns. A new encrypted
// column must be added here or a rotation would leave it on the old key.
func RotationTables() []RotationTable {
	return []RotationTable{
		{
			Name:   "devices",
			Query:  `SELECT id::text, '', secret_encrypted FROM devices ORDER BY id`,
			Update: `UPDATE devices SET secret_encrypted = $1 WHERE id = $2::uuid AND secret_encrypted = $3`,
			AAD:    func(string) []byte { return []byte("device-secret") },
		},
		{
			Name:   "messages",
			Query:  `SELECT id::text, merchant_id::text, raw_encrypted FROM messages ORDER BY id`,
			Update: `UPDATE messages SET raw_encrypted = $1 WHERE id = $2::uuid AND merchant_id = $3::uuid AND raw_encrypted = $4`,
			AAD:    func(guard string) []byte { return []byte("message:" + guard) },
		},
		{
			Name:   "webhooks",
			Query:  `SELECT id::text, '', secret_encrypted FROM webhooks ORDER BY id`,
			Update: `UPDATE webhooks SET secret_encrypted = $1 WHERE id = $2::uuid AND secret_encrypted = $3`,
			AAD:    func(string) []byte { return []byte("webhook-secret") },
		},
		{
			Name:   "totp_credentials",
			Query:  `SELECT id::text, '', secret_encrypted FROM totp_credentials ORDER BY id`,
			Update: `UPDATE totp_credentials SET secret_encrypted = $1 WHERE id = $2::uuid AND secret_encrypted = $3`,
			AAD:    func(string) []byte { return []byte("totp-secret") },
		},
	}
}

type TableReport struct {
	Name     string
	Scanned  int
	Rotated  int
	Current  int
	Changed  int
	Failures int
}

type Report struct {
	Tables []TableReport
	// VerifyOnly is true when no previous key was configured. Every row is then
	// only checked against the current key; nothing can be rotated.
	VerifyOnly bool
}

// run rotates every encrypted column. current holds the current key (and the
// previous one for decryption during the API's own use); previous is a
// decrypt-only encryptor for the old key, or nil in verify-only mode.
func run(ctx context.Context, pool *store.Store, current, previous *crypto.Encryptor) (Report, error) {
	report := Report{VerifyOnly: previous == nil}
	for _, table := range RotationTables() {
		stats, err := rotateTable(ctx, pool, table, current, previous)
		if err != nil {
			return report, fmt.Errorf("%s: %w", table.Name, err)
		}
		report.Tables = append(report.Tables, stats)
	}
	return report, nil
}

func rotateTable(ctx context.Context, st *store.Store, table RotationTable, current, previous *crypto.Encryptor) (TableReport, error) {
	stats := TableReport{Name: table.Name}
	rows, err := st.Pool().Query(ctx, table.Query)
	if err != nil {
		return stats, err
	}
	type row struct {
		id, guard string
		value     []byte
	}
	var batch []row
	for rows.Next() {
		var item row
		if err := rows.Scan(&item.id, &item.guard, &item.value); err != nil {
			rows.Close()
			return stats, err
		}
		batch = append(batch, item)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return stats, err
	}
	rows.Close()

	for _, item := range batch {
		stats.Scanned++
		context := table.AAD(item.guard)
		if previous != nil {
			plaintext, oldErr := previous.Decrypt(item.value, context)
			if oldErr == nil {
				sealed, err := current.Encrypt(plaintext, context)
				if err != nil {
					stats.Failures++
					log.Printf("rekey: %s %s cannot be re-encrypted: %v", table.Name, item.id, err)
					continue
				}
				var affected int64
				if table.Name == "messages" {
					tag, err := st.Pool().Exec(ctx, table.Update, sealed, item.id, item.guard, item.value)
					if err != nil {
						return stats, fmt.Errorf("update %s %s: %w", table.Name, item.id, err)
					}
					affected = tag.RowsAffected()
				} else {
					tag, err := st.Pool().Exec(ctx, table.Update, sealed, item.id, item.value)
					if err != nil {
						return stats, fmt.Errorf("update %s %s: %w", table.Name, item.id, err)
					}
					affected = tag.RowsAffected()
				}
				if affected == 0 {
					// The row changed while it was being processed (a device
					// re-paired, a message arrived). It stays for the next run.
					stats.Changed++
					continue
				}
				stats.Rotated++
				continue
			}
		}
		if _, err := current.Decrypt(item.value, context); err != nil {
			stats.Failures++
			log.Printf("rekey: %s %s cannot be read with the current key: %v", table.Name, item.id, err)
			continue
		}
		stats.Current++
	}
	return stats, nil
}

func printReport(report Report) {
	if report.VerifyOnly {
		log.Printf("rekey: PAYLIX_MASTER_KEY_PREVIOUS is not set; verifying stored values with the current key only")
	}
	for _, table := range report.Tables {
		log.Printf("rekey: %-16s scanned=%d rotated=%d already_current=%d changed_during_run=%d failed=%d",
			table.Name, table.Scanned, table.Rotated, table.Current, table.Changed, table.Failures)
	}
}

func failures(report Report) int {
	total := 0
	for _, table := range report.Tables {
		total += table.Failures
	}
	return total
}

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	st, err := store.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer st.Close()

	// current reads with both keys and writes with the new one; previous is a
	// decrypt-only view of the old key used to spot rows that still need work.
	current, err := crypto.NewEncryptor(cfg.MasterKey, cfg.PreviousMasterKey)
	if err != nil {
		log.Fatal(err)
	}
	var previous *crypto.Encryptor
	if len(cfg.PreviousMasterKey) > 0 {
		previous, err = crypto.NewEncryptor(cfg.PreviousMasterKey)
		if err != nil {
			log.Fatal(err)
		}
	}
	report, err := run(ctx, st, current, previous)
	if err != nil {
		log.Fatal(err)
	}
	printReport(report)
	if count := failures(report); count > 0 {
		log.Fatalf("rekey finished with %d value(s) that could not be rotated; the old key must stay configured", count)
	}
}
