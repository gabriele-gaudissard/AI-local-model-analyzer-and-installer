package main
import("context";"fmt";"net/http";"time")
func registerConversations(mux *http.ServeMux,s *session,m *memoryManager){
 mux.HandleFunc("/api/conversation",func(w http.ResponseWriter,r *http.Request){
 var a struct{Action,ID,Origin,Operation string;Expected map[string]string;Conversation conversation;Locations chatLocations;ConfirmNone,AuthorizeLocal,RemoveMemory bool;MemorySelection []memoryTarget}
 if e:=decode(w,r,&a);e!=nil{problem(w,e);return}
 // Local storage access for portable environments requires explicit session consent.
 s.Lock();if a.AuthorizeLocal{s.historyHostAllowed=true};allowed:=s.historyHostAllowed;s.Unlock()
 stores:=currentChatStorage();if !allowed{stores.Local=""}
 if a.Action=="list"{rows,issues:=stores.list();jsonOut(w,map[string]any{"Chats":rows,"Errors":issues,"Portable":isPortable(),"HostAllowed":allowed});return}
 if a.Action=="state"{st,e:=stores.inspect(a.ID);if e!=nil{problem(w,e);return};jsonOut(w,st);return}
 if a.Action=="load"{if e:=stores.check(a.Origin);e!=nil{problem(w,e);return};c,e:=readConversationIn(stores.roots()[a.Origin],a.ID);if e!=nil{problem(w,e);return};st,e:=stores.inspect(a.ID);if e!=nil{problem(w,e);return};jsonOut(w,map[string]any{"Conversation":c,"State":st});return}
 if a.Action!="apply"&&a.Action!="delete"{problem(w,fmt.Errorf("Invalid conversation."));return}
 ctx,done,ok:=s.acquire();if !ok{problem(w,fmt.Errorf("Another operation is running."));return};defer done()
 q,cancel:=context.WithTimeout(ctx,30*time.Second);defer cancel()
 if a.Action=="delete"{a.Locations=chatLocations{};a.ConfirmNone=true}
 var memoryResult memoryDeletionResult
 if a.Action=="delete"{m.mu.Lock();var e error;memoryResult,e=m.deleteChatMemory(q,a.Conversation.ID,a.RemoveMemory,a.MemorySelection);m.mu.Unlock();if e!=nil{jsonOut(w,map[string]any{"error":e.Error(),"Memory":memoryResult,"partial":true});return}}
 st,e:=stores.applyRevision(q,a.Conversation,a.Locations,a.ConfirmNone,a.Expected,a.Operation,a.Action=="delete")
 if e!=nil{jsonOut(w,map[string]any{"State":st,"error":e.Error(),"partial":st.Pending,"Memory":memoryResult});return}
 jsonOut(w,map[string]any{"State":st,"Memory":memoryResult})
 })
}
