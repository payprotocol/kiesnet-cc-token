package main

import (
	"encoding/json"
	"fmt"

	"github.com/hyperledger/fabric/core/chaincode/shim"
	"github.com/hyperledger/fabric/protos/peer"
)

const anchorAllowedMSPID = "auditor"

// getMSPID extracts MSP ID from stub.GetCreator() without protobuf dependency.
// Creator bytes are protobuf-encoded SerializedIdentity where field 1 (MSP ID) is a length-delimited string.
func getMSPID(stub shim.ChaincodeStubInterface) (string, error) {
	creator, err := stub.GetCreator()
	if err != nil {
		return "", fmt.Errorf("failed to get creator: %s", err.Error())
	}
	if len(creator) < 3 {
		return "", fmt.Errorf("invalid creator")
	}
	// protobuf field 1, wire type 2 (length-delimited) = tag byte 0x0a
	if creator[0] != 0x0a {
		return "", fmt.Errorf("unexpected creator format")
	}
	// next byte is the length of MSP ID
	mspIDLen := int(creator[1])
	if len(creator) < 2+mspIDLen {
		return "", fmt.Errorf("invalid creator length")
	}
	return string(creator[2 : 2+mspIDLen]), nil
}

// params[0] : schemaVersion
// params[1] : batchId (batch unique ID)
// params[2] : payloadHash (batch data hash)
// params[3] : commitmentHash (optional, state root etc.)
// params[4:] : signers (optional)
func anchorPut(stub shim.ChaincodeStubInterface, params []string) peer.Response {
	// authentication: only auditor MSP allowed
	mspID, err := getMSPID(stub)
	if err != nil {
		return shim.Error(err.Error())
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
	mspID, err := getMSPID(stub)
	if err != nil {
		return shim.Error(err.Error())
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
	mspID, err := getMSPID(stub)
	if err != nil {
		return shim.Error(err.Error())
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
