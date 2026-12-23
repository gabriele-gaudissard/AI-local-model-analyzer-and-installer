package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type installIdentity struct {
	Schema                       int
	ID, Platform, Backend, State string
}

func preparePortableDestination(destination string, required int64, resume bool) (string, installIdentity, error) {
	var identity installIdentity
	root := filepath.Join(filepath.Clean(destination), "LocalAI-Portable", portableInternal)
	if !resume {
		created, e := validatePortableTarget(destination, required)
		if e != nil {
			return "", identity, e
		}
		id, e := newConversationID()
		if e != nil {
			return "", identity, e
		}
		created = filepath.Join(created, portableInternal)
		if e = os.MkdirAll(created, 0700); e != nil {
			return "", identity, e
		}
		if e = hidePortableDirectory(created); e != nil {
			return "", identity, e
		}
		identity = installIdentity{1, id, platformKey(), backendName(), "incomplete"}
		raw, _ := json.Marshal(identity)
		if e = atomicWrite(filepath.Join(created, "installation.json"), raw); e != nil {
			return "", identity, e
		}
		return created, identity, nil
	}
	if !filepath.IsAbs(destination) {
		return "", identity, fmt.Errorf("Select an absolute portable directory")
	}
	raw, e := os.ReadFile(filepath.Join(root, "installation.json"))
	if e != nil {
		return "", identity, e
	}
	if len(raw) > 8192 || json.Unmarshal(raw, &identity) != nil || identity.Schema != 1 || !conversationID.MatchString(identity.ID) || identity.State != "incomplete" || identity.Platform != platformKey() || identity.Backend != backendName() {
		return "", identity, fmt.Errorf("Destination is not a compatible interrupted installation")
	}
	if markerRaw, markerErr := os.ReadFile(filepath.Join(root, portableMarker)); markerErr == nil {
		var marker portableManifest
		if json.Unmarshal(markerRaw, &marker) != nil || marker.Schema != 1 || marker.ID != identity.ID {
			return "", identity, fmt.Errorf("Destination is not a compatible interrupted installation")
		}
	} else if !os.IsNotExist(markerErr) {
		return "", identity, markerErr
	}
	free, _, e := portableDisk(root)
	if e != nil || free < uint64(required) {
		return "", identity, fmt.Errorf("Insufficient storage to resume installation")
	}
	return root, identity, nil
}
