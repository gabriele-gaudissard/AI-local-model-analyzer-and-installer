package main

import (
 "fmt"
 "os"
 "path/filepath"
 "sort"
 "strings"
 "sync/atomic"
)
var languageCodes=[]string{"en","it","es","fr","de","pt","ru","zh","ja","hi"}
var languageNames=[]string{"English","Italiano","Español","Français","Deutsch","Português","Русский","简体中文","日本語","हिन्दी"}
var currentLanguage atomic.Int32
var english=strings.NewReplacer("L'installazione è ancora in corso. Vuoi uscire? Puoi riaprire l'installer per riprovare. Se Ollama sta installando, potrebbe continuare in una finestra separata.",
"Installation is still running. Exit? You can run setup again to retry. The Ollama installer may continue separately.",
"Modello non trovato. Riapri LocalAI_Setup.exe per completare l'installazione.",
"Model not found. Run the installer again.",
"Ollama non risponde sulla porta locale 11434. Riavvia Windows e riprova.",
"Ollama is not responding on local port 11434. Restart Windows and retry.",
"[Nessuna risposta testuale. Disattiva il ragionamento e riprova.]",
"[No text output. Disable reasoning and retry.]",
"Ollama non è stato trovato. Riapri il programma di installazione.",
"Ollama was not found. Run the installer again.",
"Riprova: le parti già scaricate da Ollama non vengono eliminate.",
"Retry: Ollama keeps previously downloaded parts.",
"Impossibile aggiornare l'app. Chiudi Local AI e riprova:",
"Cannot update app. Close Local AI and retry:",
"download terminato senza conferma di successo; riprova",
"download ended without success confirmation; retry",
"Tutto pronto. Il collegamento Local AI è sul desktop.",
"Ready. The Local AI Universal shortcut is on your desktop.",
"Il modello non risulta disponibile dopo il download.",
"Model is not available after download.",
"Firma del pacchetto non valida o non verificabile:",
"Invalid or unverifiable package signature:",
"Attendi il completamento del programma ufficiale.",
"Waiting for the official installer to finish.",
"Pronto • le conversazioni restano sul computer",
"Ready • conversations stay on this computer",
"Download dei componenti del modello in corso.",
"Downloading model components.",
"risposta interrotta prima della conclusione",
"response ended before completion",
"Cerco Ollama e il modello già presenti.",
"Checking existing Ollama and model installations.",
"Controllo firma digitale di Ollama Inc.",
"Checking Ollama Inc. digital signature.",
"Avanzamento delle fasi di installazione",
"Overall installation stages",
"Salvataggio dei parametri ottimizzati.",
"Saving optimized settings.",
"Errore nella risposta. Puoi riprovare.",
"Response error. Please retry.",
"Impossibile inizializzare la finestra.",
"Cannot initialize window.",
"Contatto Hugging Face tramite Ollama.",
"Connecting to Hugging Face through Ollama.",
"Ollama sta completando il manifest.",
"Ollama is writing the manifest.",
"Connessione al servizio locale...",
"Connecting to local service...",
"Ollama verifica i dati scaricati.",
"Ollama is verifying downloaded data.",
"Installazione di Ollama saltata.",
"Skipped Ollama installation.",
"Connessione al sito ufficiale...",
"Connecting to official website...",
"Spazio insufficiente per Ollama:",
"Insufficient space for Ollama:",
"Local AI | Installazione guidata",
"Local AI | Setup",
"Impossibile creare la finestra.",
"Cannot create window.",
"Download del modello saltato.",
"Skipped model download.",
"Aggiungo Local AI al desktop.",
"Adding Local AI to desktop.",
"Installazione non completata",
"Installation incomplete",
"Avvio del servizio locale...",
"Starting local service...",
"Avvio dell'installazione...",
"Starting setup...",
"Controllo dei componenti...",
"Checking components...",
"Creazione del collegamento",
"Creating shortcut",
"Caricamento del modello...",
"Loading model...",
"Download Ollama incompleto",
"Incomplete Ollama download",
"Preparazione del download",
"Preparing download",
"Installazione completata",
"Installation complete",
"Controllo dei componenti",
"Checking components",
"Ragionamento in corso...",
"Reasoning...",
"Tempo residuo stimato: ",
"Estimated time remaining: ",
"Local AI - Chat privata",
"Local AI - Private chat",
"Collegamento non creato",
"Shortcut not created",
"Download del modello AI",
"Downloading AI model",
"Salvataggio del modello",
"Saving model",
"Configurazione dell'app",
"Configuring app",
"Installazione di Ollama",
"Installing Ollama",
"Verifica / preparazione",
"Checking / preparing",
"Local AI | Chat privata",
"Local AI | Private chat",
"Connessione a Ollama...",
"Connecting to Ollama...",
"Generazione in corso...",
"Generating...",
"Modello non disponibile",
"Model unavailable",
"Verifica del pacchetto",
"Verifying package",
"Reasoning in corso...",
"Reasoning...",
"Installazione Ollama:",
"Ollama installation:",
"Collegamento desktop:",
"Desktop shortcut:",
"Download del modello:",
"Model download:",
"Reasoning in corso...",
"Reasoning...",
"Modello già presente",
"Model already installed",
"Verifica del modello",
"Verifying model",
"Download completato.",
"Download complete.",
"Calcolo velocità...",
"Calculating speed...",
"Desktop non trovato",
"Desktop not found",
"Ollama già presente",
"Ollama already installed",
"Avvio del motore AI",
"Starting AI engine",
"Risposta interrotta",
"Response stopped",
"Download di Ollama",
"Downloading Ollama",
"In attesa di dati",
"Waiting for data",
"Firma non valida:",
"Invalid signature:",
"Modello scaricato",
"Model downloaded",
"Tempo trascorso: ",
"Elapsed: ",
"File principale:",
"Main file:",
"Download Ollama:",
"Ollama download:",
"Tempo residuo: ",
"Time remaining: ",
"Modalità locale",
"Local mode",
"Connessione...",
"Connecting...",
"Apri Local AI",
"Open Local AI",
"Preparazione",
"Preparing",
"Ragionamento",
"Reasoning",
"[Interrotto]",
"[Stopped]",
"Nuova chat",
"New chat",
"Interrompi",
"Stop",
"[Risposta]",
"[Answer]",
"scaricati",
"downloaded",
"In corso",
"Working",
"Solo CPU",
"CPU only",
"Riprova",
"Retry",
"Errore:",
"Error:",
"Chiudi",
"Close",
"Pronto",
"Ready",
"liberi",
"free",
"Invia",
"Send",
"Esci",
"Exit",
"Tu\r\n",
"You\r\n")
const localeRowsD = `Ollama download:|Download Ollama:|Descarga de Ollama:|Téléchargement d'Ollama :|Ollama-Download:|Transferência do Ollama:|Загрузка Ollama:|Ollama 下载：|Ollama 取得：|Ollama डाउनलोड:
Language saved.|Lingua salvata.|Idioma guardado.|Langue enregistrée.|Sprache gespeichert.|Idioma guardado.|Язык сохранён.|语言已保存。|言語を保存しました。|भाषा सहेजी गई।
Cannot restart application.|Impossibile riavviare l'app.|No se pudo reiniciar la aplicación.|Impossible de redémarrer l'application.|Anwendung kann nicht neu gestartet werden.|Não foi possível reiniciar a aplicação.|Не удалось перезапустить приложение.|无法重启应用。|アプリを再起動できません。|ऐप पुनः आरंभ नहीं हो सका।
Restarting to install update...|Riavvio per installare aggiornamento...|Reiniciando para instalar actualización...|Redémarrage pour installer la mise à jour...|Neustart zur Update-Installation...|A reiniciar para instalar atualização...|Перезапуск для установки обновления...|正在重启以安装更新...|更新のインストールのため再起動...|अपडेट इंस्टॉल के लिए पुनः आरंभ...
Update verification failed.|Verifica aggiornamento fallita.|Falló la verificación de actualización.|Échec de vérification de mise à jour.|Updateprüfung fehlgeschlagen.|Falha na verificação de atualização.|Ошибка проверки обновления.|更新验证失败。|更新の検証に失敗しました。|अपडेट सत्यापन विफल।
Unsupported shortcut path|Percorso collegamento non supportato|Ruta de acceso no compatible|Chemin du raccourci non pris en charge|Nicht unterstützter Verknüpfungspfad|Caminho do atalho não suportado|Неподдерживаемый путь ярлыка|不支持的快捷方式路径|非対応のショートカットパス|शॉर्टकट पथ असमर्थित
Model unavailable|Modello non disponibile|Modelo no disponible|Modèle indisponible|Modell nicht verfügbar|Modelo indisponível|Модель недоступна|模型不可用|モデル利用不可|मॉडल उपलब्ध नहीं
Invalid update request|Richiesta aggiornamento non valida|Solicitud de actualización no válida|Demande de mise à jour invalide|Ungültige Update-Anfrage|Pedido de atualização inválido|Недопустимый запрос обновления|无效更新请求|更新要求が無効|अपडेट अनुरोध अमान्य
Invalid updater|Updater non valido|Actualizador no válido|Programme de mise à jour invalide|Ungültiges Updateprogramm|Atualizador inválido|Недопустимый обновлятор|无效更新程序|アップデーターが無効|अपडेटर अमान्य
Invalid update binary|Eseguibile aggiornamento non valido|Ejecutable de actualización no válido|Exécutable de mise à jour invalide|Ungültige Update-Datei|Executável de atualização inválido|Недопустимый файл обновления|无效更新程序文件|更新バイナリが無効|अपडेट बाइनरी अमान्य
Update is ready.|Aggiornamento pronto.|Actualización preparada.|Mise à jour prête.|Update bereit.|Atualização pronta.|Обновление готово.|更新已就绪。|更新の準備完了。|अपडेट तैयार है।
Update check|Controllo aggiornamenti|Búsqueda de actualizaciones|Recherche de mises à jour|Updateprüfung|Verificação de atualizações|Проверка обновлений|更新检查|更新確認|अपडेट जाँच`
var dictionaries,translationTables=buildDictionaries()
func buildDictionaries()([]map[string]string,[]*strings.Replacer){
 maps:=make([]map[string]string,len(languageCodes));tables:=make([]*strings.Replacer,len(languageCodes))
 for i:=range maps{maps[i]=map[string]string{}}
 for _,line:=range strings.Split(localeRowsA+"\n"+localeRowsB+"\n"+localeRowsC+"\n"+localeRowsD+"\n"+localeRowsE+"\n"+localeRowsF,"\n"){
  f:=strings.Split(line,"|");if len(f)!=len(maps){panic("invalid locale row")}
  for i:=range maps{maps[i][f[0]]=f[i]}
 }
 for key,translations:=range extraUI{for i,code:=range languageCodes{if value:=translations[code];value!=""{maps[i][key]=value}}}
 for i,m:=range maps{keys:=make([]string,0,len(m));for k:=range m{keys=append(keys,k)}
  sort.Slice(keys,func(a,b int)bool{if len(keys[a])==len(keys[b]){return keys[a]<keys[b]};return len(keys[a])>len(keys[b])})
  pairs:=make([]string,0,len(keys)*2);for _,k:=range keys{pairs=append(pairs,k,m[k])};tables[i]=strings.NewReplacer(pairs...)
 }
 return maps,tables
}
func languageIndex(code string)int{for i,v:=range languageCodes{if v==code{return i}};return -1}
func languagePath()string{return filepath.Join(appDir(),"language.txt")}
func loadLanguage(){currentLanguage.Store(0);if b,e:=os.ReadFile(languagePath());e==nil{if i:=languageIndex(strings.TrimSpace(string(b)));i>=0{currentLanguage.Store(int32(i))}}}
func saveLanguage(code string)error{idx:=languageIndex(code);if idx<0{return fmt.Errorf("Could not save language.")};return atomicWrite(languagePath(),[]byte(code+"\n"))}
func languageID()string{return languageCodes[currentLanguage.Load()]}
func normalizeUI(s string)string{if universal(){return english.Replace(s)};return s}
func translateUI(s string)string{if !universal(){return s};return translationTables[currentLanguage.Load()].Replace(normalizeUI(s))}
