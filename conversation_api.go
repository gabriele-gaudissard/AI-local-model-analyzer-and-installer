package main

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

func registerConversations(mux *http.ServeMux, s *session, m *memoryManager) {
	mux.HandleFunc("/api/conversation", func(w http.ResponseWriter, r *http.Request) {
		var a struct {
			Action, ID, Origin, Operation                                      string
			Expected                                                           map[string]string
			Conversation                                                       conversation
			Locations                                                          chatLocations
			ConfirmNone, AuthorizeLocal, RemoveMemory, MemorySelectionExplicit bool
			MemorySelection                                                    []memoryTarget
		}
		if e := decode(w, r, &a); e != nil {
			problem(w, e)
			return
		}
		// Local storage access for portable environments requires explicit session consent.
		s.Lock()
		if a.AuthorizeLocal {
			s.historyHostAllowed = true
		}
		allowed := s.historyHostAllowed
		s.Unlock()
		stores := currentChatStorage()
		if !allowed {
			stores.Local = ""
		}
		m.mu.Lock()
		memoryLocalAllowed := m.hostAllowed
		memoryPortable := m.usb.Dir != ""
		m.mu.Unlock()
		stores.MemoryCheck = func(origin string) error {
			if origin == "local" && memoryLocalAllowed || origin == "usb" && memoryPortable {
				return nil
			}
			return fmt.Errorf("Memory storage unavailable or not authorized")
		}
		if a.Action == "list" {
			rows, issues := stores.list()
			jsonOut(w, map[string]any{"Chats": rows, "Errors": issues, "Portable": isPortable(), "HostAllowed": allowed})
			return
		}
		if a.Action == "state" {
			st, e := stores.inspect(a.ID)
			if e != nil {
				problem(w, e)
				return
			}
			jsonOut(w, st)
			return
		}
		if a.Action == "load" {
			if e := stores.check(a.Origin); e != nil {
				problem(w, e)
				return
			}
			c, e := readConversationIn(stores.roots()[a.Origin], a.ID)
			if e != nil {
				problem(w, e)
				return
			}
			st, e := stores.inspect(a.ID)
			if e != nil {
				problem(w, e)
				return
			}
			jsonOut(w, map[string]any{"Conversation": c, "State": st})
			return
		}
		if a.Action != "apply" && a.Action != "delete" {
			problem(w, fmt.Errorf("Invalid conversation."))
			return
		}
		ctx, done, ok := s.acquire()
		if !ok {
			problem(w, fmt.Errorf("Another operation is running."))
			return
		}
		defer done()
		q, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
		if a.Action == "delete" {
			a.Locations = chatLocations{}
			a.ConfirmNone = true
		}
		if a.Action == "delete" {
			current, e := stores.inspect(a.Conversation.ID)
			if e != nil {
				problem(w, e)
				return
			}
			if current.Operation != a.Operation {
				for _, origin := range []string{"local", "usb"} {
					if current.Tokens[origin] != a.Expected[origin] {
						problem(w, fmt.Errorf("Conversation revision changed; reload before applying changes"))
						return
					}
				}
			}
		}
		var memoryResult memoryDeletionResult
		if a.Action == "delete" {
			m.mu.Lock()
			var e error
			memoryResult, e = m.deleteChatMemory(q, a.Conversation.ID, a.RemoveMemory, a.MemorySelection, a.MemorySelectionExplicit)
			m.mu.Unlock()
			if e != nil {
				jsonOut(w, map[string]any{"error": localizedError(e.Error()), "technical": e.Error(), "Memory": presentMemoryDeletion(memoryResult), "MemoryLimited": !memoryLocalAllowed, "partial": true})
				return
			}
		}
		st, e := stores.applyRevision(q, a.Conversation, a.Locations, a.ConfirmNone, a.Expected, a.Operation, a.Action == "delete")
		if e != nil {
			jsonOut(w, map[string]any{"State": st, "error": localizedError(e.Error()), "technical": e.Error(), "partial": st.Pending, "Memory": presentMemoryDeletion(memoryResult), "MemoryLimited": !memoryLocalAllowed})
			return
		}
		jsonOut(w, map[string]any{"State": st, "Memory": presentMemoryDeletion(memoryResult), "MemoryLimited": !memoryLocalAllowed})
	})
}
