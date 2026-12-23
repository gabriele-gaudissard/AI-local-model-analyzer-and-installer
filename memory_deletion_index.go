package main

// Ephemeral lookup only: no embedding/search index or private content is persisted.
// Loading deletion files once avoids N×M removable-drive reads during retrieval.
type memoryDeletionIndex struct {
	ids     map[string]bool
	sources map[string]map[string]bool
}

func indexMemoryDeletions(records []memoryDeletion) memoryDeletionIndex {
	out := memoryDeletionIndex{map[string]bool{}, map[string]map[string]bool{}}
	for _, d := range records {
		for _, r := range d.Records {
			out.ids[r.ID] = true
			if out.sources[r.Fingerprint] == nil {
				out.sources[r.Fingerprint] = map[string]bool{}
			}
			for _, id := range r.Sources {
				out.sources[r.Fingerprint][id] = true
			}
		}
	}
	return out
}

// Provenance never authorizes deleting a distinct existing identity.
func (index memoryDeletionIndex) blocks(r memoryRecord) bool { return index.ids[r.ID] }
func (index memoryDeletionIndex) excludedSource(r memoryRecord) bool {
	for _, id := range r.ConversationIDs {
		if index.sources[r.Fingerprint][id] {
			return true
		}
	}
	return false
}
func (s memoryStore) excludedSource(r memoryRecord) (bool, error) {
	index, e := s.deletionIndex()
	return index.excludedSource(r), e
}
func (s memoryStore) deletionIndex() (memoryDeletionIndex, error) {
	records, e := s.deletions()
	return indexMemoryDeletions(records), e
}
