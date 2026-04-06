package main

import (
	"github.com/key-inside/kiesnet-ccpkg/txtime"
)

// Anchor _
type Anchor struct {
	DOCTYPEID      string       `json:"@anchor"`                  // batchId
	SchemaVersion  string       `json:"schema_version"`           // schema version
	PayloadHash    string       `json:"payload_hash"`             // batch data hash
	CommitmentHash string       `json:"commitment_hash,omitempty"` // state root etc.
	Signers        []string     `json:"signers,omitempty"`         // signers
	CreatedTime    *txtime.Time `json:"created_time,omitempty"`
}

// GetID implements Identifiable interface
func (a *Anchor) GetID() string {
	return a.DOCTYPEID
}
