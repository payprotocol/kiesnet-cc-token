package main

import (
	"encoding/json"

	"github.com/hyperledger/fabric/core/chaincode/shim"
	"github.com/key-inside/kiesnet-ccpkg/txtime"
	"github.com/pkg/errors"
)

// AnchorStub _
type AnchorStub struct {
	stub shim.ChaincodeStubInterface
}

// NewAnchorStub _
func NewAnchorStub(stub shim.ChaincodeStubInterface) *AnchorStub {
	return &AnchorStub{stub}
}

// CreateKey _
func (ab *AnchorStub) CreateKey(batchID string) string {
	return "ANCHOR_" + batchID
}

// GetAnchor _
func (ab *AnchorStub) GetAnchor(batchID string) (*Anchor, error) {
	data, err := ab.GetAnchorState(batchID)
	if err != nil {
		return nil, err
	}
	anchor := &Anchor{}
	if err = json.Unmarshal(data, anchor); err != nil {
		return nil, errors.Wrap(err, "failed to unmarshal the anchor")
	}
	return anchor, nil
}

// GetAnchorState _
func (ab *AnchorStub) GetAnchorState(batchID string) ([]byte, error) {
	data, err := ab.stub.GetState(ab.CreateKey(batchID))
	if err != nil {
		return nil, errors.Wrap(err, "failed to get the anchor state")
	}
	if data != nil {
		return data, nil
	}
	return nil, NotExistedAnchorError{batchID: batchID}
}

// AnchorExists returns true if the anchor exists
func (ab *AnchorStub) AnchorExists(batchID string) (bool, error) {
	data, err := ab.stub.GetState(ab.CreateKey(batchID))
	if err != nil {
		return false, errors.Wrap(err, "failed to get the anchor state")
	}
	return data != nil, nil
}

// PutAnchor _
func (ab *AnchorStub) PutAnchor(anchor *Anchor) error {
	data, err := json.Marshal(anchor)
	if err != nil {
		return errors.Wrap(err, "failed to marshal the anchor")
	}
	if err = ab.stub.PutState(ab.CreateKey(anchor.DOCTYPEID), data); err != nil {
		return errors.Wrap(err, "failed to put the anchor state")
	}
	return nil
}

// CreateAnchor creates a new anchor and puts it to the state.
func (ab *AnchorStub) CreateAnchor(batchID, schemaVersion, payloadHash, commitmentHash string, signers []string) (*Anchor, error) {
	ts, err := txtime.GetTime(ab.stub)
	if err != nil {
		return nil, errors.Wrap(err, "failed to get the timestamp")
	}

	anchor := &Anchor{
		DOCTYPEID:      batchID,
		SchemaVersion:  schemaVersion,
		PayloadHash:    payloadHash,
		CommitmentHash: commitmentHash,
		Signers:        signers,
		CreatedTime:    ts,
	}
	if err = ab.PutAnchor(anchor); err != nil {
		return nil, errors.Wrap(err, "failed to create the anchor")
	}

	return anchor, nil
}
