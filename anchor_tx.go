package main

import (
	"encoding/json"

	"github.com/hyperledger/fabric/core/chaincode/lib/cid"
	"github.com/hyperledger/fabric/core/chaincode/shim"
	"github.com/hyperledger/fabric/protos/peer"
)

const anchorAllowedMSPID = "auditor"

// params[0] : schemaVersion
// params[1] : batchId (batch unique ID)
// params[2] : payloadHash (batch data hash)
// params[3] : commitmentHash (optional, state root etc.)
// params[4:] : signers (optional)
func anchorPut(stub shim.ChaincodeStubInterface, params []string) peer.Response {
	// authentication: only auditor MSP allowed
	mspID, err := cid.GetMSPID(stub)
	if err != nil {
		return shim.Error("failed to get MSP ID")
	}
	if mspID != anchorAllowedMSPID {
		return shim.Error("unauthorized: only auditor MSP is allowed")
	}

	// param check
	if len(params) < 3 {
		return shim.Error("incorrect number of parameters. expecting 3+")
	}

	schemaVersion := params[0]
	if len(schemaVersion) == 0 {
		return shim.Error("schema version is required")
	}

	batchID := params[1]
	if len(batchID) == 0 {
		return shim.Error("batch id is required")
	}

	payloadHash := params[2]
	if len(payloadHash) == 0 {
		return shim.Error("payload hash is required")
	}

	// optional params
	commitmentHash := ""
	if len(params) > 3 {
		commitmentHash = params[3]
	}

	var signers []string
	if len(params) > 4 {
		signers = params[4:]
	}

	ab := NewAnchorStub(stub)

	// idempotent: if already exists, return existing anchor
	exists, err := ab.AnchorExists(batchID)
	if err != nil {
		return responseError(err, "failed to check the anchor existence")
	}
	if exists {
		anchor, err := ab.GetAnchor(batchID)
		if err != nil {
			return responseError(err, "failed to get the anchor")
		}
		data, err := json.Marshal(anchor)
		if err != nil {
			return shim.Error("failed to marshal the anchor")
		}
		return shim.Success(data)
	}

	anchor, err := ab.CreateAnchor(batchID, schemaVersion, payloadHash, commitmentHash, signers)
	if err != nil {
		return responseError(err, "failed to put the anchor")
	}

	data, err := json.Marshal(anchor)
	if err != nil {
		return shim.Error("failed to marshal the anchor")
	}

	return shim.Success(data)
}

// params[0] : batchId
func anchorGet(stub shim.ChaincodeStubInterface, params []string) peer.Response {
	// authentication: only auditor MSP allowed
	mspID, err := cid.GetMSPID(stub)
	if err != nil {
		return shim.Error("failed to get MSP ID")
	}
	if mspID != anchorAllowedMSPID {
		return shim.Error("unauthorized: only auditor MSP is allowed")
	}

	if len(params) != 1 {
		return shim.Error("incorrect number of parameters. expecting 1")
	}

	batchID := params[0]
	if len(batchID) == 0 {
		return shim.Error("batch id is required")
	}

	ab := NewAnchorStub(stub)
	anchor, err := ab.GetAnchor(batchID)
	if err != nil {
		return responseError(err, "failed to get the anchor")
	}

	data, err := json.Marshal(anchor)
	if err != nil {
		return shim.Error("failed to marshal the anchor")
	}

	return shim.Success(data)
}

// params[0] : batchId
func anchorExists(stub shim.ChaincodeStubInterface, params []string) peer.Response {
	// authentication: only auditor MSP allowed
	mspID, err := cid.GetMSPID(stub)
	if err != nil {
		return shim.Error("failed to get MSP ID")
	}
	if mspID != anchorAllowedMSPID {
		return shim.Error("unauthorized: only auditor MSP is allowed")
	}

	if len(params) != 1 {
		return shim.Error("incorrect number of parameters. expecting 1")
	}

	batchID := params[0]
	if len(batchID) == 0 {
		return shim.Error("batch id is required")
	}

	ab := NewAnchorStub(stub)
	exists, err := ab.AnchorExists(batchID)
	if err != nil {
		return responseError(err, "failed to check the anchor existence")
	}

	result := struct {
		BatchID string `json:"batch_id"`
		Exists  bool   `json:"exists"`
	}{
		BatchID: batchID,
		Exists:  exists,
	}
	data, err := json.Marshal(result)
	if err != nil {
		return shim.Error("failed to marshal the result")
	}

	return shim.Success(data)
}
