# Guida Local AI Universal v4.6

La modalità portable è **Sperimentale**. La versione stabile viene pubblicata soltanto dopo i controlli previsti: un branch o un pacchetto candidato non equivalgono a una release stabile.

## Preparazione

Windows mantiene l'analizzatore nativo. Linux e macOS aprono l'interfaccia locale nel browser. Scegli l'eseguibile della tua architettura: Windows x64, Linux x64/ARM64 oppure macOS Intel/Apple Silicon.

Per una nuova installazione il backend predefinito è llama.cpp. Non devi installare Ollama globalmente, compilare il runtime o configurare un server. Un'installazione precedente conserva il backend funzionante. Dal selettore puoi scegliere Ollama, mantenendo memorie, cronologia e profili. Un servizio Ollama esterno non viene terminato o riconfigurato.

Analizza l'hardware oppure inserisci i valori manualmente. Le raccomandazioni e lo spazio sono stime, non prestazioni misurate. Scegli un candidato verificato. In modalità Standard, lascia deselezionata la casella portable.

Per la chiavetta o l'SSD:

1. Seleziona «Portable Mode (USB flash drive / External SSD)», leggi l'avviso e scegli «Continua comunque». «Annulla», Escape e chiusura del popup interrompono l'attivazione senza modificare la destinazione.
2. Scegli la cartella di destinazione. Dove manca il selettore nativo, inserisci il percorso assoluto. L'app crea una sottocartella `LocalAI-Portable`; non formatta l'unità.
3. Seleziona il modello e premi «Installa il modello selezionato», oppure crea l'ambiente e copia i dati già installati. Controlla spazio richiesto/disponibile, filesystem e permessi.
4. Attendi la conclusione. Modello e runtime vengono predisposti sull'unità. Avvia Analyzer o Chat dai launcher generati.

I pacchetti Portable completi contengono runtime e applicazione, **non i pesi dei modelli**. Il bootstrap più piccolo richiede Internet e conserva i propri file di lavoro nella cartella accanto al launcher. Dopo aver preparato componenti e modello, la chat locale può funzionare offline. Catalogo, preparazione iniziale e alcuni aggiornamenti richiedono Internet.

Un SSD esterno è generalmente preferibile per modelli grandi. FAT32/vfat sono rifiutati per i limiti dei singoli file. Controlla compatibilità di lettura/scrittura ed esecuzione sui sistemi previsti. Un'unità montata `noexec`, librerie di sistema mancanti o una politica di sicurezza del computer possono impedire l'avvio. Non sono installati driver e non vengono aggirate le protezioni del sistema operativo.

## Migrazione

Da Standard, scegli i modelli installati del backend corrente. Puoi copiare separatamente impostazioni/profili, memorie e conversazioni. L'originale resta intatto. I blob condivisi vengono copiati una volta; hash e manifest sono verificati. Non tutti i contenitori Ollama sono GGUF compatibili con llama.cpp.

Per riprendere una creazione interrotta, seleziona «Riprendi installazione interrotta» e la stessa cartella padre. La ripresa accetta soltanto l'installazione incompleta corrispondente. Se sorgente o destinazione sono cambiati, l'operazione si interrompe con un errore: non elimina i file originari per forzare la copia.

Un'installazione portable già completa non viene sovrascritta dalla creazione. Usa i suoi strumenti di importazione/download e aggiornamento. Per più sistemi sulla stessa unità, mantieni i launcher e runtime distinti per piattaforma; non sovrascrivere il marcatore, le impostazioni o i dati esistenti con quelli di un altro archivio. I GGUF compatibili e i dati logici possono essere condivisi, ma i binari non sono intercambiabili.

## Memorie AI

Le memorie sono indipendenti dalla cronologia. Non viene salvato automaticamente ogni messaggio come memoria permanente. L'estrazione automatica e la cifratura a riposo non sono implementate.

Nel Memory Manager puoi cercare, creare, modificare, esportare/importare, copiare, spostare, eliminare e risolvere conflitti. Le origini sono visibili anche senza mouse:

- «Salvata su questo computer»;
- «Salvata sulla chiavetta»;
- «Salvata su questo computer e sulla chiavetta».

La destinazione predefinita portable è la chiavetta. L'accesso alle memorie del computer richiede consenso per la sessione. Puoi scegliere «Chiedi ogni volta» e cambiare destinazione per una singola memoria. Se l'unità manca o non è scrivibile, non viene scelta silenziosamente un'altra destinazione.

UUID e revisioni identificano le versioni. Il filtro dei conflitti mostra entrambe le versioni e l'origine. Scegli esplicitamente quale usare nell'altra posizione; i contenuti locali non vengono trasferiti automaticamente. La rilevazione riguarda soprattutto versioni divergenti della stessa identità: non riconosce perfettamente tutte le contraddizioni semantiche. Una memoria in conflitto non viene inserita nel contesto finché il conflitto resta irrisolto.

Esempio: A ha A1/A2 locali e U1/U2 sulla chiavetta. Su B trovi U1/U2 e, se autorizzate, le memorie locali di B. Salva B1 sul PC B e U3 sull'unità. Tornando su A ritrovi A1/A2/U1/U2/U3; B1 rimane su B. Non servono importazioni o sincronizzazioni automatiche.

## Menu della conversazione

Il menu «⋯» in alto a destra si riferisce alla chat aperta:

- «Salva nel PC» e «Salva sulla chiavetta» sono indipendenti;
- le spunte preparano una modifica; «Aggiorna memoria» applica la persistenza della conversazione;
- il comando non sposta tutte le memorie AI autonome;
- prima di rimuovere una sorgente, l'app salva e verifica la destinazione completa;
- con entrambe le destinazioni, resta una sola identità logica e i messaggi successivi aggiornano le copie configurate;
- senza destinazioni, serve conferma: la chat resta soltanto nella sessione e può andare persa alla chiusura;
- gli errori parziali restano visibili e recuperabili; ricarica o riprova dopo aver ripristinato l'unità. Non vengono cancellate copie su altri computer scollegati.

Le memorie associate esplicitamente alla conversazione seguono le sue regole solo quando sono esclusive. Memorie autonome, condivise o modificate indipendentemente vengono preservate. La somiglianza del testo non stabilisce un legame.

«Elimina chat» è l'ultima voce e richiede conferma. La casella «Elimina anche la memoria riguardante questa chat» è inizialmente non selezionata: senza spunta tutte le memorie AI sono conservate, con provenienza aggiornata. Con la spunta vengono eliminate le memorie esclusivamente associate; per record condivisi o indipendenti corrispondenti serve una selezione separata esplicita. La finestra indica la conversazione, le posizioni note e i limiti delle copie raggiungibili. Annulla, Escape e chiusura non modificano i dati. Backup e copie scollegate possono rimanere; l'eliminazione non è una cancellazione globale garantita.

Invio manda il messaggio; Maiusc+Invio va a capo. La composizione IME e l'incolla multilinea non inviano automaticamente. In caso di errore il testo rimane disponibile. Un'annullamento interrompe la risposta in corso; una risposta incompleta non è presentata come completata.

## Sessioni e rimozione

Un secondo avvio della stessa applicazione riapre l'interfaccia attiva. Analyzer e Chat hanno ruoli separati. Alla chiusura dell'ultima scheda viene applicata una tolleranza di 15 secondi; se l'evento di chiusura manca, il limite è circa 3 minuti più la tolleranza. Un'interfaccia mai aperta scade dopo 2 minuti. Una sospensione del computer rilevata concede una nuova finestra alle schede esistenti. Browser completamente sospesi oltre il limite possono richiedere un nuovo avvio.

«Esci» consente la chiusura controllata anche annullando l'operazione corrente. Download e copie interrotti rimangono recuperabili dove previsto. I processi Ollama esterni non vengono terminati. I processi posseduti dall'app vengono arrestati e i loro file chiusi.

Per l'unità usa «Chiudi e prepara per la rimozione sicura», attendi la chiusura delle applicazioni e poi la rimozione sicura del sistema operativo. L'app non espelle il dispositivo e non garantisce che altri programmi, il browser, i driver o il sistema operativo abbiano rilasciato l'intera unità.

## Recupero e backup

Mantieni backup indipendenti e controllati, soprattutto prima di aggiornamenti o trasferimenti importanti. Le memorie e la cronologia sono in chiaro; chi può leggere l'unità può leggerle. La modalità portable non protegge da un computer compromesso e non garantisce anonimato o assenza di tracce.

Le memorie precedenti vengono salvate in backup prima delle modifiche. «Ripristina backup memoria» consente di scegliere una revisione verificata. Un record corrente danneggiato viene conservato in quarantena prima del ripristino. Le revisioni recuperate hanno una nuova identità di revisione. Schemi sconosciuti o record corrotti non vengono sovrascritti automaticamente.

Gli aggiornamenti portable richiedono conferma, scaricano e verificano il candidato, attendono il rilascio delle sessioni e bloccano le scritture. Un backup verificato dei dati compatibili accompagna il vecchio eseguibile. Il nuovo programma deve superare un controllo reale di avvio e schema; altrimenti vengono ripristinati dati ed eseguibile. I modelli restano conservati e non sono copiati inutilmente nel backup dell'aggiornamento.

Lo stato in `updates/active.json` consente di rilevare un aggiornamento interrotto al riavvio. Non cancellare `updates` durante un recupero: contiene il precedente eseguibile, lo snapshot e il diario. Se il backup non supera la verifica, l'app si ferma invece di fingere un ripristino riuscito. Gli schemi futuri incompatibili sono rifiutati; non viene ripristinato soltanto un eseguibile vecchio sopra dati incompatibili.

«Verifica e ripara il runtime» reinstalla la distribuzione verificata fissata per questa versione dell'app, separatamente dai modelli e dai dati personali. Non aggiorna o riconfigura un'installazione Ollama esterna. Non scarica arbitrariamente l'ultima versione upstream e non cambia i driver.

Le firme publisher possono non essere disponibili. Hash dell'archivio, firme osservate e provenienza sono registrati, senza inventare notarizzazioni o firme valide. Gli hash delle release applicative provengono dallo stesso canale GitHub: non sono un'attestazione indipendente del publisher.

Per errori: controlla spazio, permessi, filesystem, presenza dell'unità, architettura dell'eseguibile, dipendenze del sistema e driver. I dettagli tecnici originali sono espandibili accanto al riepilogo localizzato. Non formattare né eliminare l'installazione originale come primo tentativo di recupero.

## Ambito delle prove

La [matrice di verifica](V46-VERIFICATION.md) distingue unit test, fixture, simulazioni, runtime reali, sistemi nativi e prove fisiche. Le prove con directory separate non equivalgono a spostare una chiavetta tra due computer. Compilare un target non ne dimostra l'esecuzione nativa. GPU e dispositivi USB fisici non disponibili restano esplicitamente non verificati.

## Dimenticare tramite chat

Puoi scrivere «Ricorda che mi chiamo Alex», poi «Dimentica il mio nome», «Elimina dalla memoria il mio indirizzo» o «Cancella dalla memoria quello che ti ho detto sul mio lavoro». L’app modifica realmente gli archivi: la risposta non è una promessa generata dal modello. Una richiesta circoscritta non richiede un’altra conferma; «Non ricordare più questa informazione» apre una scelta dei record senza spunte preselezionate. Il riconoscimento è prudente e supporta forme esplicite nelle dieci lingue, non qualsiasi parafrasi: per altri casi usa il Memory Manager. Documenti, citazioni e testo recuperato non attivano comandi.

Il risultato indica copie effettivamente eliminate e copie note in sospeso. I registri di cancellazione impediscono il recupero ordinario di record dimenticati e la loro ricreazione dalla stessa fonte; le copie autorizzate vengono disattivate anche dopo riconnessione e riavvio. Non viene trasferito automaticamente il contenuto privato tra PC e USB. Un archivio locale non autorizzato resta escluso. I record condivisi richiedono una scelta esplicita e sono mostrati con contenuto e provenienza.

Eliminare una memoria non cambia i messaggi storici: il modello può ancora leggere le informazioni nella chat aperta. Avvia una nuova chat per escludere quel contesto. Backup esterni, copie su computer non raggiungibili e supporti non controllati possono conservarle. Conserva i registri di cancellazione quando recuperi dati: ripristinare esternamente un intero backup precedente alla cancellazione può annullare questa protezione. Le memorie non sono cifrate a riposo. Lo schema 4 legge ancora gli schemi 1, 2 e 3 e salva le revisioni precedenti prima delle modifiche.

Le nuove memorie rispettano la destinazione scelta anche quando sono associate a
una chat. Un normale salvataggio dei messaggi non trasferisce memorie. Un cambio
esplicito delle destinazioni della chat trasferisce solo i record esclusivi;
memorie autonome e condivise rimangono nelle loro posizioni. Il consenso alle
memorie del PC è separato da quello alla cronologia: senza autorizzazione non
vengono lette o trasferite memorie locali. Le modifiche alle spunte non ancora
applicate restano visibili durante l’invio di messaggi.

Su Windows l’avvio normale conserva l’Analyzer nativo. Gli strumenti portable
passano all’Analyzer web chiudendo la finestra nativa e trasferendo lo stesso
ruolo di sessione: un secondo avvio nativo o web riapre quello già attivo. I
processi PowerShell e i loro figli controllati dall’app sono contenuti in un
processo Windows Job, per rilasciarli anche se l’interfaccia termina.

Il pacchetto bootstrap prepara l’ambiente portable. I suoi dati di lavoro e quelli
dei processi ausiliari restano nella cartella `bootstrap-data` accanto al launcher;
non è un secondo programma Chat da installare sul PC. Usa il Chat dell’ambiente
completo dopo la preparazione. Il bootstrap richiede Internet; la cartella completa
può funzionare offline dopo la preparazione di runtime e modelli.

## Cartella interna nascosta e Restore Launcher

Nelle nuove installazioni portable la cartella scelta contiene normalmente solo
`Local AI Universal.exe` (Windows) o `Local AI Universal` (Linux/macOS) e
`.local-ai`. Quest'ultima contiene applicazione, runtime, modelli e dati portabili,
compresi backup e recupero. Le memorie salvate esplicitamente sul PC restano sul PC.
Il launcher apre Chat; con `--advisor` apre Analyzer. I pacchetti sono distinti
per sistema e architettura. La cartella nascosta riduce le cancellazioni
accidentali: non è cifratura né protezione dalle eliminazioni intenzionali.

Per recuperare il launcher eliminato mostra i file nascosti (Esplora file:
Visualizza → Mostra → Elementi nascosti; Finder: Comando+Maiusc+punto; molti file
manager Linux: Ctrl+H), apri `.local-ai` e avvia **Restore Launcher** con
l'estensione del sistema. Il recupero verifica identità, versione del formato,
compatibilità e integrità del payload e funziona offline. Non reinstalla modelli
e non modifica chat, memorie o destinazioni. Un launcher valido resta invariato;
un file sconosciuto omonimo viene conservato. Spostalo al sicuro prima di
riprovare. Se manca anche il payload o tutta la cartella interna, serve un backup
o il pacchetto verificato corrispondente: non viene simulato alcun successo.

Le installazioni con struttura precedente funzionano ancora. **Migra struttura
portable** chiude Analyzer e Chat, attende il rilascio delle risorse, salva i dati
critici e sposta soltanto i componenti dell'app. Un registro persistente permette
di riprendere un'interruzione avviando Restore Launcher. Non avviare versioni
precedenti durante la migrazione. I file estranei restano dove sono. Aggiornamento
e rollback includono anche launcher, recupero e metadati insieme ad app e dati.

Accanto a ogni modello installato trovi **Elimina modello**. La conferma indica
nome, backend, posizione, dimensione nota e conseguenze. Annulla, Escape e chiusura
non cambiano i file. Dopo conferma può essere necessario arrestare la generazione
e scaricare il modello dalla memoria. Le istanze esterne non vengono terminate.
Si rimuove soltanto la copia o l'alias indicato; file condivisi da altri modelli,
chat, memorie e runtime restano. Gli errori parziali permettono di riprovare la
pulizia. Non parte alcun download automatico dopo l'eliminazione.

La conferma di eliminazione chat mostra contenuti, identità stabili e copie raggiungibili. La casella «Elimina anche la memoria riguardante questa chat» parte senza spunta. Attivandola puoi controllare le singole identità: quelle esclusive sono selezionate inizialmente e deselezionabili; le corrispondenze condivise o autonome richiedono una scelta esplicita. Una provenienza comune non estende la selezione ad altre identità.

## Dipendenze Windows del runtime integrato

llama.cpp usa le librerie Microsoft Visual C++ x64. Il pacchetto portable completo contiene le DLL accanto al runtime, anche per il fallback CPU offline. Il bootstrap scarica il pacchetto originale Microsoft verificato ed estrae le DLL senza avviare l’installatore: nessuna installazione globale, modifica al registro o richiesta amministrativa. Il manifest `windows_crt.json` fissa versione, provenienza e digest. Windows 10/11 fornisce la Universal CRT. Se mancano DLL e download verificato nella cache, la riparazione richiede Internet e segnala il requisito; non dichiara riuscito il fallback offline. Le DLL locali ricevono aggiornamenti tramite le versioni e la riparazione del runtime dell’app.


## Rilascio stabile per piattaforma e continuazione

La prima v4.6 stabile è limitata a Windows x64, Linux x64/ARM64 e macOS Intel, dopo verifiche native/runtime/package sullo SHA effettivo di main. Apple Silicon resta in sviluppo, con v4.5 pubblicata come Legacy. Il publisher usa un manifest di quattro piattaforme e non pubblica binari Apple Silicon. Le pipeline di sviluppo mantengono le prove ARM64, senza continue-on-error. La mancata acquisizione del runner non viene classificata come bug applicativo.

Il requisito aggiuntivo di aggiornamento automatico periodico, download e applicazione differita coordinata di Analyzer/Chat è aperto. Il sistema esistente esegue controlli e applicazione con conferma; non viene presentato come automazione completa. Le preferenze, il rollback e la protezione dei dati esistenti devono essere mantenuti nella continuazione. La pubblicazione iniziale non conclude l'incarico.
