package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
)

type memoryIntent struct{ Action, Subject, Content string }

// Parse only a standalone command from the authenticated message composer.
// Quoted text, attachments, model output and retrieved memories never call this API.
func parseMemoryIntent(text string) memoryIntent {
	text = strings.TrimSpace(text)
	if text == "" || strings.ContainsAny(text, "\n\r\"“”«»`>") {
		return memoryIntent{}
	}
	lower := strings.ToLower(text)
	for _, prefix := range []string{"please ", "per favore, ", "per favore "} {
		if strings.HasPrefix(lower, prefix) {
			text = strings.TrimSpace(text[len(prefix):])
			lower = strings.ToLower(text)
			break
		}
	}
	for _, suffix := range []string{"を忘れて", " भूल जाओ"} {
		if strings.HasSuffix(lower, suffix) {
			return memoryIntent{Action: "forget", Subject: memorySubject(strings.TrimSpace(strings.TrimSuffix(lower, suffix)))}
		}
	}
	for _, prefix := range []string{"ricordati che ", "ricorda che ", "remember that ", "recuerda que ", "souviens-toi que ", "merke dir ", "lembre que ", "запомни ", "请记住", "覚えてください", "याद रखो "} {
		if strings.HasPrefix(lower, prefix) {
			content := strings.TrimSpace(text[len(prefix):])
			if content != "" {
				return memoryIntent{Action: "remember", Content: content}
			}
		}
	}
	for _, prefix := range []string{"dimentica ", "elimina dalla memoria ", "cancella dalla memoria ", "non ricordare più ", "forget ", "delete from memory ", "stop remembering ", "olvida ", "elimina de la memoria ", "oublie ", "supprime de la mémoire ", "vergiss ", "lösche aus dem gedächtnis ", "esqueça ", "apague da memória ", "забудь ", "удали из памяти ", "忘记", "从记忆中删除", "忘れて", "記憶から削除", "भूल जाओ ", "याददाश्त से हटाओ "} {
		if strings.HasPrefix(lower, prefix) {
			subject := strings.TrimSpace(lower[len(prefix):])
			return memoryIntent{Action: "forget", Subject: memorySubject(subject)}
		}
	}
	return memoryIntent{}
}
func memorySubject(subject string) string {
	subject = strings.Trim(subject, " .!。！")
	for category, aliases := range map[string][]string{
		"name":    {"il mio nome", "my name", "mi nombre", "mon nom", "meinen namen", "mein name", "meu nome", "моё имя", "мое имя", "我的名字", "私の名前", "मेरा नाम"},
		"address": {"il mio indirizzo", "my address", "mi dirección", "mon adresse", "meine adresse", "meu endereço", "мой адрес", "我的地址", "私の住所", "मेरा पता"},
		"work":    {"quello che ti ho detto sul mio lavoro", "il mio lavoro", "my job", "my work", "mi trabajo", "mon travail", "meinen beruf", "meu trabalho", "мою работу", "我的工作", "私の仕事", "मेरा काम"},
	} {
		for _, v := range aliases {
			if subject == v {
				return category
			}
		}
	}
	return ""
}
func memoryMatches(r memoryRecord, subject string) bool {
	if subject == "" {
		return true
	}
	category := strings.ToLower(r.Category)
	if category == subject {
		return true
	}
	text := strings.ToLower(r.Content)
	patterns := map[string][]string{"name": {"mi chiamo ", "il mio nome è ", "my name is ", "me llamo ", "mi nombre es ", "je m'appelle ", "mon nom est ", "ich heiße ", "meu nome é ", "меня зовут ", "我的名字是", "私の名前は", "मेरा नाम "}, "address": {"il mio indirizzo è ", "my address is ", "mi dirección es ", "mon adresse est ", "meine adresse ist ", "meu endereço é ", "мой адрес ", "我的地址是", "私の住所は", "मेरा पता "}, "work": {"il mio lavoro ", "lavoro come ", "i work as ", "my job is ", "trabajo como ", "je travaille ", "ich arbeite ", "trabalho como ", "я работаю ", "我的工作是", "私の仕事は", "मेरा काम "}}
	for _, v := range patterns[subject] {
		if strings.HasPrefix(text, v) {
			return true
		}
	}
	return false
}
func (m *memoryManager) commandEffects(subject string) []memoryEffect {
	out := []memoryEffect{}
	for _, entry := range mergeMemory(m.stores()).Entries {
		for _, c := range entry.Copies {
			if memoryMatches(c.Record, subject) {
				out = append(out, memoryEffect{Target: memoryTarget{c.Origin, c.Record.ID, c.Record.Revision}, Content: c.Record.Content})
			}
		}
	}
	return out
}
func commandNeedsChoice(intent memoryIntent, effects []memoryEffect) bool {
	if intent.Subject == "" {
		return true
	}
	contents := map[string]bool{}
	for _, e := range effects {
		contents[e.Content] = true
		if !memoryMatches(memoryRecord{Content: e.Content}, intent.Subject) {
			return true
		}
		if strings.ContainsAny(e.Content, "\n;") || strings.Contains(e.Content, ". ") {
			return true
		}
	}
	return len(contents) > 1
}
func (m *memoryManager) registerCommands(mux *http.ServeMux, s *session) {
	mux.HandleFunc("/api/memory-command", func(w http.ResponseWriter, r *http.Request) {
		var a struct {
			Action, Text, Source, ChatID, Destination, Operation string
			Selected                                             []memoryTarget
			Confirmed                                            bool
		}
		if e := decode(w, r, &a); e != nil {
			problem(w, e)
			return
		}
		if a.Source != "composer" && a.Action != "chat-plan" {
			problem(w, fmt.Errorf("Invalid memory command source"))
			return
		}
		m.mu.Lock()
		defer m.mu.Unlock()
		if a.Action == "chat-plan" {
			jsonOut(w, map[string]any{"Effects": m.chatMemoryEffects(a.ChatID)})
			return
		}
		intent := parseMemoryIntent(a.Text)
		if intent.Action == "" {
			jsonOut(w, map[string]any{"Handled": false})
			return
		}
		if e := reconcileMemoryDeletions(m.stores()); e != nil {
			problem(w, e)
			return
		}
		effects := m.commandEffects(intent.Subject)
		choice := commandNeedsChoice(intent, effects)
		if a.Action == "plan" {
			jsonOut(w, map[string]any{"Handled": true, "Intent": intent.Action, "Effects": effects, "NeedChoice": choice, "Destination": m.prefs.Destination})
			return
		}
		if a.Action != "execute" {
			problem(w, fmt.Errorf("Invalid memory action"))
			return
		}
		ctx, done, ok := s.acquire()
		if !ok {
			problem(w, fmt.Errorf("Another operation is running."))
			return
		}
		defer done()
		if intent.Action == "remember" {
			if !conversationID.MatchString(a.ChatID) || !conversationID.MatchString(a.Operation) {
				problem(w, fmt.Errorf("Invalid conversation."))
				return
			}
			destination := a.Destination
			if destination == "" {
				destination = m.prefs.Destination
			}
			store, e := m.store(destination)
			if e != nil {
				problem(w, e)
				return
			}
			n, e := newMemory(intent.Content, "")
			if e != nil {
				problem(w, e)
				return
			}
			for _, category := range []string{"name", "address", "work"} {
				if memoryMatches(n, category) {
					n.Category = category
					n.Fingerprint = memoryFingerprint(n.Content, n.Category)
					break
				}
			}
			n.ID = a.Operation
			n.ConversationIDs = []string{a.ChatID}
			if old, err := store.read(n.ID); err == nil {
				if old.Deleted || old.Fingerprint != n.Fingerprint || !memoryHasChat(old, a.ChatID) {
					problem(w, fmt.Errorf("Memory changed; refresh and try again"))
					return
				}
			} else if e = store.write(n, ""); e != nil {
				problem(w, e)
				return
			}
			if !m.prefs.Enabled {
				next := m.prefs
				next.Enabled = true
				raw, _ := json.Marshal(next)
				if e = atomicWrite(filepath.Join(appDir(), "memory-preferences.json"), raw); e != nil {
					problem(w, e)
					return
				}
				m.prefs = next
			}
			jsonOut(w, map[string]any{"Handled": true, "Saved": true, "Origin": destination})
			return
		}
		if len(effects) == 0 {
			jsonOut(w, map[string]any{"Handled": true, "NotFound": true})
			return
		}
		if choice && !a.Confirmed {
			problem(w, fmt.Errorf("Select the memories to forget"))
			return
		}
		allowed := map[memoryTarget]bool{}
		for _, effect := range effects {
			allowed[effect.Target] = true
		}
		targets := a.Selected
		if !choice && len(targets) == 0 {
			for _, effect := range effects {
				targets = append(targets, effect.Target)
			}
		}
		for _, target := range targets {
			if !allowed[target] {
				problem(w, fmt.Errorf("Memory changed; refresh and try again"))
				return
			}
		}
		result, e := m.forget(ctx, targets)
		if e != nil {
			problem(w, e)
			return
		}
		jsonOut(w, map[string]any{"Handled": true, "Result": presentMemoryDeletion(result)})
	})
}

func queryMemorySubject(query, subject string) bool {
	tokens := words(query)
	q := strings.ToLower(query)
	aliases := map[string][]string{"name": {"nome", "name", "nombre", "nom", "namen", "имя", "名字", "名前", "नाम"}, "address": {"indirizzo", "address", "dirección", "adresse", "endereço", "адрес", "地址", "住所", "पता"}, "work": {"lavoro", "job", "work", "trabajo", "travail", "beruf", "trabalho", "работа", "工作", "仕事", "काम"}}
	for _, term := range aliases[subject] {
		if tokens[term] {
			return true
		}
		if len([]rune(term)) < 3 && strings.Contains(q, term) {
			return true
		}
	}
	return false
}
