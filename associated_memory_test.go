package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestChatAssociatedMemoryDestinations(t *testing.T) {
	c := chatStorage{Local: t.TempDir(), USB: t.TempDir()}
	ctx := context.Background()
	conv := conversation{Title: "association"}
	st, e := c.apply(ctx, conv, chatLocations{Local: true}, false)
	if e != nil {
		t.Fatal(e)
	}
	conv.ID = st.ID
	local := memoryStore{Dir: filepath.Join(c.Local, "memory", "default"), Origin: "local"}
	usb := memoryStore{Dir: filepath.Join(c.USB, "memory", "default"), Origin: "usb"}
	exclusive, _ := newMemory("exclusive", "")
	exclusive.ConversationIDs = []string{conv.ID}
	if e = local.write(exclusive, ""); e != nil {
		t.Fatal(e)
	}
	independent, _ := newMemory("independent", "")
	if e = local.write(independent, ""); e != nil {
		t.Fatal(e)
	}
	other, _ := newConversationID()
	shared, _ := newMemory("shared", "")
	shared.ConversationIDs = []string{conv.ID, other}
	if e = local.write(shared, ""); e != nil {
		t.Fatal(e)
	}
	st, e = c.apply(ctx, conv, chatLocations{USB: true}, false)
	if e != nil {
		t.Fatal(e)
	}
	moved, e := usb.read(exclusive.ID)
	if e != nil || moved.Deleted {
		t.Fatal(moved, e)
	}
	gone, _ := local.read(exclusive.ID)
	if !gone.Deleted {
		t.Fatal("exclusive source retained")
	}
	retained, _ := local.read(shared.ID)
	if retained.Deleted || !memoryHasChat(retained, conv.ID) || !memoryHasChat(retained, other) {
		t.Fatal("shared references lost", retained)
	}
	if _, e := usb.read(shared.ID); e == nil {
		t.Fatal("shared local memory copied without separate consent")
	}
	if r, e := local.read(independent.ID); e != nil || r.Deleted {
		t.Fatal("independent lost")
	}
	if _, e = c.apply(ctx, conv, chatLocations{}, true); e != nil {
		t.Fatal(e)
	}
	if r, _ := usb.read(exclusive.ID); !r.Deleted {
		t.Fatal("exclusive memory survived session-only transition")
	}
}

func TestConversationTransferPreservesUnauthorizedLocalMemories(t *testing.T) {
	c := chatStorage{Local: t.TempDir(), USB: t.TempDir()}
	record := conversation{Title: "private association"}
	state, e := c.apply(context.Background(), record, chatLocations{Local: true}, false)
	if e != nil {
		t.Fatal(e)
	}
	record.ID = state.ID
	local := memoryStore{Dir: filepath.Join(c.Local, "memory", "default"), Origin: "local"}
	usb := memoryStore{Dir: filepath.Join(c.USB, "memory", "default"), Origin: "usb"}
	r := putAssociated(t, local, "private local fact", record.ID)
	c.MemoryCheck = func(origin string) error {
		if origin == "local" {
			return fmt.Errorf("Memory storage unavailable or not authorized")
		}
		return nil
	}
	if _, e = c.apply(context.Background(), record, chatLocations{USB: true}, false); e != nil {
		t.Fatal(e)
	}
	got, e := local.read(r.ID)
	if e != nil || got.Deleted || got.Revision != r.Revision {
		t.Fatal("unauthorized memory changed", got, e)
	}
	if _, e = usb.read(r.ID); !os.IsNotExist(e) {
		t.Fatal("private memory transferred without access consent", e)
	}
}
func TestMissingMemoryDestinationConsentPreservesSource(t *testing.T) {
	c := chatStorage{Local: t.TempDir(), USB: t.TempDir()}
	record := conversation{Title: "consent"}
	state, e := c.apply(context.Background(), record, chatLocations{USB: true}, false)
	if e != nil {
		t.Fatal(e)
	}
	record.ID = state.ID
	usb := memoryStore{Dir: filepath.Join(c.USB, "memory", "default"), Origin: "usb"}
	r := putAssociated(t, usb, "portable associated fact", record.ID)
	c.MemoryCheck = func(origin string) error {
		if origin == "local" {
			return fmt.Errorf("Memory storage unavailable or not authorized")
		}
		return nil
	}
	if _, e = c.apply(context.Background(), record, chatLocations{Local: true}, false); e == nil {
		t.Fatal("unauthorized destination accepted")
	}
	got, e := usb.read(r.ID)
	if e != nil || got.Deleted {
		t.Fatal("source lost", got, e)
	}
}
