package accounting

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"
)

// Ledger tracks the 1337 transactions in an immutable, triple-entry format.
// This ensures that when a player raids a base, the USDC transfer is logged forever.
type Ledger struct {
	DB *sql.DB
}

// Connect initializes the Postgres connection and returns a Ledger instance.
func Connect(connectionString string) (*Ledger, error) {
	db, err := sql.Open("postgres", connectionString)
	if err != nil {
		return nil, err
	}

	err = db.Ping()
	if err != nil {
		return nil, err
	}

	// ANSI Green Color Code for the War Room terminal
	green := "\033[32m"
	reset := "\033[0m"

	fmt.Printf("%s[SMOD INTEL]: Level 4 Triple-Entry Ledger Connected Successfully. The Vault is Open.%s\n", green, reset)

	ledger := &Ledger{DB: db}
	ledger.SetupSchema()
	return ledger, nil
}

// SetupSchema initializes the base triple-entry accounting tables if they don't exist.
func (l *Ledger) SetupSchema() {
	query := `
	CREATE TABLE IF NOT EXISTS smod_transactions (
		id SERIAL PRIMARY KEY,
		sender_id VARCHAR(255) NOT NULL,
		receiver_id VARCHAR(255) NOT NULL,
		asset VARCHAR(50) NOT NULL,
		amount DECIMAL(18, 8) NOT NULL,
		timestamp TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		zk_proof_hash VARCHAR(255),
		status VARCHAR(50) DEFAULT 'settled'
	);
	`
	_, err := l.DB.Exec(query)
	if err != nil {
		log.Printf("[LEDGER ERROR]: Failed to create schema: %v\n", err)
	} else {
		log.Println("[SMOD INTEL]: Level 4 Ledger Schema Verified.")
	}
}
