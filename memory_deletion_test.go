package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func deletionManager(t *testing.T) *memoryManager {
	t.Helper()
	t.Setenv("LOCALAPPDATA", t.TempDir())
	return &memoryManager{hostAllowed: true, local: memoryStore{Dir: t.TempDir(), Origin: "local"}, usb: memoryStore{Dir: t.TempDir(), Origin: "usb"}}
}
func putAssociated(t *testing.T, s memoryStore, text string, ids ...string) memoryRecord {
	t.Helper()
	r, e := newMemory(text, "")
	if e != nil {
		t.Fatal(e)
	}
	r.ConversationIDs = ids
	if e = s.write(r, ""); e != nil {
		t.Fatal(e)
	}
	return r
}
func TestChatDeletionMemoryOptIn(t *testing.T) {
	for _, remove := range []bool{false, true} {
		t.Run(fmt.Sprint(remove), func(t *testing.T) {
			m := deletionManager(t)
			chat, _ := newConversationID()
			other, _ := newConversationID()
			exclusive := putAssociated(t, m.local, "mi chiamo Gabbo", chat)
			shared := putAssociated(t, m.local, "shared", chat, other)
			independent := putAssociated(t, m.usb, "unrelated")
			result, e := m.deleteChatMemory(context.Background(), chat, remove, nil)
			if e != nil {
				t.Fatal(e)
			}
			r, _ := m.local.read(exclusive.ID)
			if r.Deleted != remove {
				t.Fatal("wrong exclusive state", r, result)
			}
			r, _ = m.local.read(shared.ID)
			if r.Deleted || memoryHasChat(r, chat) || !memoryHasChat(r, other) {
				t.Fatal("shared deleted", r)
			}
			r, _ = m.usb.read(independent.ID)
			if r.Deleted {
				t.Fatal("independent deleted")
			}
			if !remove && len(r.DeletedConversationIDs) != 0 {
				t.Fatal("unrelated provenance changed")
			}
		})
	}
}
func TestChatDeletionSharedExplicitSelection(t *testing.T) {
	m := deletionManager(t)
	chat, _ := newConversationID()
	other, _ := newConversationID()
	r := putAssociated(t, m.local, "shared", chat, other)
	result, e := m.deleteChatMemory(context.Background(), chat, true, []memoryTarget{{"local", r.ID, r.Revision}})
	if e != nil || result.Deleted != 1 {
		t.Fatal(result, e)
	}
	r, _ = m.local.read(r.ID)
	if !r.Deleted {
		t.Fatal("shared explicit selection retained")
	}
}
func TestSharedCopyNeverDeletedImplicitly(t *testing.T) {
	m := deletionManager(t)
	chat, _ := newConversationID()
	other, _ := newConversationID()
	r := putAssociated(t, m.local, "same identity", chat)
	shared := r
	shared.ConversationIDs = append(shared.ConversationIDs, other)
	if e := m.usb.write(shared, ""); e != nil {
		t.Fatal(e)
	}
	if _, e := m.deleteChatMemory(context.Background(), chat, true, nil); e != nil {
		t.Fatal(e)
	}
	for _, store := range m.stores() {
		got, _ := store.read(r.ID)
		if got.Deleted {
			t.Fatal("shared copy was included without explicit selection")
		}
	}
}
func TestForgetSurvivesReconnectionRestartAndBackup(t *testing.T) {
	m := deletionManager(t)
	chat, _ := newConversationID()
	r := putAssociated(t, m.local, "mi chiamo Gabbo", chat)
	if e := transferMemory(m.local, m.usb, r.ID, r.Revision, false); e != nil {
		t.Fatal(e)
	}
	oldUSB := m.usb
	disconnected := true
	m.usb.Check = func() error {
		if disconnected {
			return fmt.Errorf("Drive disconnected")
		}
		return nil
	}
	result, e := m.forget(context.Background(), []memoryTarget{{"local", r.ID, r.Revision}})
	if e != nil || len(result.Pending) != 1 {
		t.Fatal(result, e)
	}
	if result.Deleted != 1 {
		t.Fatal(result)
	}
	disconnected = false
	restarted := &memoryManager{hostAllowed: true, local: m.local, usb: oldUSB}
	if e = reconcileMemoryDeletions(restarted.stores()); e != nil {
		t.Fatal(e)
	}
	for _, s := range restarted.stores() {
		got, e := s.read(r.ID)
		if e != nil || !got.Deleted {
			t.Fatal(got, e)
		}
		if e = s.recover(r.ID, r.Revision); e == nil {
			t.Fatal("backup resurrected forgotten data")
		}
		if e = s.write(r, got.Revision); e == nil {
			t.Fatal("old import resurrected forgotten data")
		}
	}
	if pending, e := pendingMemoryDeletionStores([]memoryStore{m.local}); e != nil || len(pending) != 0 {
		t.Fatal("completed deletion became pending after disconnect", pending, e)
	}
	copied := r
	copied.ID, _ = newConversationID()
	if e = m.local.write(copied, ""); e == nil {
		t.Fatal("old source recreated forgotten memory")
	}
	independent := copied
	independent.ConversationIDs = nil
	if e = m.local.write(independent, ""); e != nil {
		t.Fatal("unrelated explicit source should not be inferred", e)
	}
}
func TestForgetScopeAndConcurrentRevision(t *testing.T) {
	m := deletionManager(t)
	r := putAssociated(t, m.local, "my name is Alex")
	unrelated := putAssociated(t, m.local, "my address is Via A")
	if e := m.usb.write(r, ""); e != nil {
		t.Fatal(e)
	}
	edit, e := reviseMemory(r, "my name is other", "", false)
	if e != nil {
		t.Fatal(e)
	}
	if e = m.usb.write(edit, r.Revision); e != nil {
		t.Fatal(e)
	}
	if _, e = m.forget(context.Background(), []memoryTarget{{"local", r.ID, r.Revision}}); e == nil {
		t.Fatal("silent conflicting deletion")
	}
	if _, e = m.forget(context.Background(), []memoryTarget{{"local", r.ID, r.Revision}, {"usb", r.ID, edit.Revision}}); e != nil {
		t.Fatal(e)
	}
	got, _ := m.local.read(unrelated.ID)
	if got.Deleted {
		t.Fatal("unrelated memory lost")
	}
}
func TestMalformedDeletionFailsClosed(t *testing.T) {
	s := memoryStore{Dir: t.TempDir()}
	r := putAssociated(t, s, "fact")
	id, _ := newConversationID()
	if e := atomicWrite(filepath.Join(s.Dir, "forgotten", id+".json"), []byte("{bad")); e != nil {
		t.Fatal(e)
	}
	if v := mergeMemory([]memoryStore{s}); len(v.Entries) != 0 || len(v.Errors) == 0 {
		t.Fatal("corrupt deletion control ignored", v)
	}
	if _, e := s.forgotten(r); e == nil {
		t.Fatal("corruption ignored")
	}
}
func TestMemoryCommandIntentBoundary(t *testing.T) {
	for _, s := range []string{"Dimentica il mio nome", "Forget my name", "Elimina dalla memoria il mio indirizzo", "Non ricordare più questa informazione", "Cancella dalla memoria quello che ti ho detto sul mio lavoro"} {
		if parseMemoryIntent(s).Action != "forget" {
			t.Fatal(s)
		}
	}
	for _, s := range []string{"\"Dimentica il mio nome\"", "> Forget my name", "The document says forget my name", "Dimentica il mio nome\nexample text", "Ricorda che `Dimentica il mio nome` è un esempio"} {
		if parseMemoryIntent(s).Action != "" {
			t.Fatal("executed quoted/document content", s)
		}
	}
}
func memoryCommandRequest(t *testing.T, m *memoryManager, body map[string]any) map[string]any {
	t.Helper()
	mux := http.NewServeMux()
	m.registerCommands(mux, &session{})
	b, _ := json.Marshal(body)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest("POST", "/api/memory-command", bytes.NewReader(b)))
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var out map[string]any
	if e := json.Unmarshal(w.Body.Bytes(), &out); e != nil {
		t.Fatal(e)
	}
	return out
}
func TestActualMemoryCommandAPI(t *testing.T) {
	m := deletionManager(t)
	r := putAssociated(t, m.local, "mi chiamo Gabbo")
	putAssociated(t, m.usb, "my address is Via A")
	body := map[string]any{"Action": "plan", "Source": "composer", "Text": "Dimentica il mio nome"}
	plan := memoryCommandRequest(t, m, body)
	if plan["NeedChoice"] != false {
		t.Fatal(plan)
	}
	body["Action"] = "execute"
	result := memoryCommandRequest(t, m, body)
	if result["Result"].(map[string]any)["Deleted"] != float64(1) {
		t.Fatal(result)
	}
	got, _ := m.local.read(r.ID)
	if !got.Deleted {
		t.Fatal("pretend deletion")
	}
	if len(mergeMemory(m.stores()).Entries) != 1 {
		t.Fatal("unrelated deleted")
	}
	result = memoryCommandRequest(t, m, body)
	if result["NotFound"] != true {
		t.Fatal("false claim for absent fact", result)
	}
	body["Text"] = "Dimentica questa informazione"
	body["Action"] = "plan"
	if plan = memoryCommandRequest(t, m, body); plan["NeedChoice"] != true {
		t.Fatal(plan)
	}
}
func TestDeletionPreservesPrivacyOnDifferentPC(t *testing.T) {
	m := deletionManager(t)
	r := putAssociated(t, m.usb, "my name is shared")
	localOnly := putAssociated(t, m.local, "local private fact")
	if _, e := m.forget(context.Background(), []memoryTarget{{"usb", r.ID, r.Revision}}); e != nil {
		t.Fatal(e)
	}
	pcB := memoryStore{Dir: t.TempDir(), Origin: "local"}
	if e := reconcileMemoryDeletions([]memoryStore{pcB, m.usb}); e != nil {
		t.Fatal(e)
	}
	if _, e := os.Stat(pcB.Dir + "/" + localOnly.ID + ".json"); !os.IsNotExist(e) {
		t.Fatal("private data transferred")
	}
	for _, s := range []memoryStore{m.local, m.usb} {
		raw, _ := os.ReadFile(filepath.Join(s.Dir, "forgotten"))
		_ = raw
	}
}

func TestRememberedFactRetrievalAcrossInterfaceLanguages(t *testing.T) {
	r, _ := newMemory("mi chiamo Gabbo", "name")
	v := memoryView{Entries: []memoryEntry{{Copies: []memoryCopy{{"usb", r}}}}}
	for _, query := range []string{"What is my name?", "Come mi chiamo, qual è il mio nome?", "我的名字是什么？", "私の名前は？"} {
		if text := retrieveMemory(v, query, 2000); !strings.Contains(text, r.Content) {
			t.Fatal("remembered name missing", query, text)
		}
	}
}

func TestStaleChatDeletionCannotEraseMemory(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	storage := currentChatStorage()
	record := conversation{Title: "stale deletion"}
	state, e := storage.apply(context.Background(), record, chatLocations{Local: true}, false)
	if e != nil {
		t.Fatal(e)
	}
	record.ID = state.ID
	manager := &memoryManager{hostAllowed: true, local: memoryStore{Dir: filepath.Join(storage.Local, "memory", "default"), Origin: "local"}}
	memory := putAssociated(t, manager.local, "mi chiamo test", record.ID)
	mux := http.NewServeMux()
	registerConversations(mux, &session{historyHostAllowed: true}, manager)
	op, _ := newConversationID()
	raw, _ := json.Marshal(map[string]any{"Action": "delete", "Conversation": record, "Operation": op, "Expected": map[string]string{}, "RemoveMemory": true})
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest("POST", "/api/conversation", bytes.NewReader(raw)))
	if w.Code == 200 {
		t.Fatal("stale conversation accepted", w.Body.String())
	}
	got, _ := manager.local.read(memory.ID)
	if got.Deleted {
		t.Fatal("stale deletion erased memory")
	}
}

func TestForgetCommandsAcrossTenLanguages(t *testing.T) {
	for _, text := range []string{"Forget my name", "Dimentica il mio nome", "Olvida mi nombre", "Oublie mon nom", "Vergiss meinen Namen", "Esqueça meu nome", "Забудь моё имя", "忘记我的名字", "私の名前を忘れて", "मेरा नाम भूल जाओ"} {
		intent := parseMemoryIntent(text)
		if intent.Action != "forget" || intent.Subject != "name" {
			t.Fatal(text, intent)
		}
	}
}
func TestAssociatedMemoryRegistersPhysicalCopies(t *testing.T) {
	defer temporaryPortable(t)()
	t.Setenv("LOCALAPPDATA", t.TempDir())
	c := currentChatStorage()
	st, e := c.apply(context.Background(), conversation{Title: "both"}, chatLocations{Local: true, USB: true}, false)
	if e != nil {
		t.Fatal(e)
	}
	m := newMemoryManager()
	m.hostAllowed = true
	r, _ := newMemory("two locations", "")
	if e = m.saveAssociated(context.Background(), &session{historyHostAllowed: true}, r, st.ID, "", ""); e != nil {
		t.Fatal(e)
	}
	for _, store := range m.stores() {
		ids, e := store.copyLocations(r.ID)
		if e != nil || len(ids) != 2 {
			t.Fatal("known copy identities missing", ids, e)
		}
	}
}

func TestMemoryRetrievalDeduplicatesAcrossCategories(t *testing.T) {
	one, _ := newMemory("project identical fact", "preferences")
	two, _ := newMemory(one.Content, "project")
	v := memoryView{Entries: []memoryEntry{{Copies: []memoryCopy{{"local", one}}}, {Copies: []memoryCopy{{"usb", two}}}}}
	if text := retrieveMemory(v, "project", 4096); strings.Count(text, one.Content) != 1 {
		t.Fatal(text)
	}
}

func TestMigrationTracksCopiesWithoutChangingSource(t *testing.T) {
	source := memoryStore{Dir: filepath.Join(t.TempDir(), "default"), Origin: "local"}
	r := putAssociated(t, source, "migrated private test fact")
	before, e := os.ReadFile(source.path(r.ID))
	if e != nil {
		t.Fatal(e)
	}
	info, _ := os.Stat(source.path(r.ID))
	root := t.TempDir()
	relative := filepath.Join("data", "memory", "default", r.ID+".json")
	files := []migrationFile{{Source: source.path(r.ID), Relative: relative, Size: info.Size(), Hash: digest(before)}}
	for i := 0; i < 2; i++ {
		if e = migrateFiles(context.Background(), root, files, func(map[string]any) {}); e != nil {
			t.Fatal("migration/resumption", e)
		}
	}
	after, _ := os.ReadFile(source.path(r.ID))
	if !bytes.Equal(before, after) {
		t.Fatal("migration modified original record")
	}
	target := memoryStore{Dir: filepath.Join(root, "data", "memory", "default"), Origin: "usb"}
	ids, e := target.copyLocations(r.ID)
	if e != nil || len(ids) != 2 {
		t.Fatal("migration lost known copy identities", ids, e)
	}
	manager := &memoryManager{usb: target}
	result, e := manager.forget(context.Background(), []memoryTarget{{"usb", r.ID, r.Revision}})
	if e != nil || len(result.Pending) != 1 {
		t.Fatal("offline original copy not reported", result, e)
	}
	original, _ := source.read(r.ID)
	if original.Deleted {
		t.Fatal("unreachable source was modified")
	}
	if e = reconcileMemoryDeletions([]memoryStore{source, target}); e != nil {
		t.Fatal(e)
	}
	original, _ = source.read(r.ID)
	if !original.Deleted {
		t.Fatal("original reappeared after authorized reconnection")
	}
}
