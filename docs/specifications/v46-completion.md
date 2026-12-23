Continua lo sviluppo del progetto:
https://github.com/gabriele-gaudissard/AI-local-model-analyzer-and-installer

Riprendi il lavoro esistente sulla v4.6 e completa le specifiche già richieste, senza eliminare o ridurre funzionalità.

Questo prompt integra tutte le specifiche e le correzioni precedenti. Non autorizza a ignorare requisiti precedenti non ripetuti qui.

Non limitarti a produrre un altro rapporto dei requisiti mancanti: implementa i punti incompleti, correggi i problemi, esegui le verifiche e procedi alla pubblicazione stabile quando i criteri sono soddisfatti.

Continua autonomamente finché rimangono attività obbligatorie pertinenti ed eseguibili.

Scrivi “TASK FINITA” soltanto quando il lavoro richiesto è realmente completato, verificato e pubblicato, secondo le condizioni finali di questo prompt.

1. PUNTO DI PARTENZA

Nel tuo ultimo rapporto hai indicato:
- Branch development/v4.6.
- PR n. 1 aggiornata ma ancora in bozza.
- Versione 4.6.0 in sviluppo.
- Sorgente verificato al commit 013e0d1.
- Commit 9c4cd1d contenente soltanto il resoconto delle verifiche.
- Release stabile pubblicata ancora v4.5.

Verifica lo stato effettivo del repository prima di lavorare. Se nel frattempo è avanzato, continua dalla versione attuale senza effettuare downgrade o sovrascrivere modifiche successive.

Leggi AGENTS.md, audit tecnico, documentazione, PR e pipeline pertinenti.

Conserva quanto già implementato:
- llama.cpp integrato.
- Compatibilità Ollama.
- Runtime isolati e gestione dei processi posseduti.
- Portable e bootstrap.
- Memoria ibrida e Memory Manager.
- Conflitti e recupero dei backup.
- Sessioni web.
- Menu chat e destinazioni.
- Conferme e popup.
- Invio/Maiusc+Invio.
- Documentazione e traduzioni.

Le verifiche precedenti sono una baseline. Non usarle per dichiarare verificato codice modificato successivamente.

Ricostruisci i requisiti dalle specifiche precedenti disponibili e dalla documentazione del progetto. Se manca un’informazione indispensabile, dichiaralo senza inventarla.

2. PRIORITÀ DI COMPLETAMENTO

Affronta i punti ancora incompleti, dando precedenza a:
1. Aggiornamenti portable e rollback compatibile con i dati.
2. Protezione dalle modifiche concorrenti della stessa chat.
3. Trasferimenti e migrazioni interrotti.
4. Gestione completa delle destinazioni di chat e memoria associata.
5. Capacità mancanti del backend integrato.
6. Traduzioni.
7. Pacchetti, licenze e test di accettazione.
8. Pubblicazione stabile.

Puoi adattare l’ordine alle dipendenze tecniche effettive.

Mantieni una checklist nel repository con requisito, implementazione, verifica ed eventuale impedimento concreto.

Non segnare come completata una funzione soltanto perché documentata o coperta da un mock.

3. AGGIORNAMENTI AUTOMATICI PORTABLE

Completa il sistema di aggiornamento portable, integrandolo con il canale stabile del progetto.

Implementa:
- Rilevamento della versione disponibile.
- Verifica di compatibilità con sistema operativo e architettura.
- Download con avanzamento e ripresa quando supportata.
- Verifica dell’integrità e della provenienza.
- Preparazione dei file prima della sostituzione.
- Gestione degli eseguibili in uso, anche su Windows.
- Arresto coordinato dei componenti posseduti.
- Riavvio e controllo dell’esito.
- Recupero dopo interruzioni.

Non modificare dati o componenti di altre installazioni.

Non richiedere privilegi amministrativi per il normale aggiornamento portable sui sistemi supportati, salvo limiti concreti da documentare.

Non cambiare la destinazione portable e non spostare silenziosamente dati sul computer.

4. ROLLBACK APPLICATIVO E DEI DATI

Il rollback deve ripristinare un insieme compatibile di applicazione, configurazione e dati.

Non basta ripristinare il vecchio eseguibile dopo aver modificato irreversibilmente lo schema dei dati.

Prevedi:
- Versionamento degli schemi.
- Verifica della compatibilità prima dell’aggiornamento.
- Backup o snapshot dei dati interessati.
- Migrazioni recuperabili.
- Stato persistente dell’operazione.
- Controlli di salute dopo il riavvio.
- Ripristino coordinato in caso di fallimento.

Durante la finestra critica impedisci o coordina le scritture, evitando che un rollback perda messaggi o memorie salvati dopo il backup.

Non duplicare inutilmente tutti i modelli per creare un backup dell’aggiornamento. Distingui dati modificati, componenti sostituiti e file grandi riutilizzabili.

Non eliminare prematuramente le risorse necessarie al recupero.

Prova almeno:
- Aggiornamento riuscito.
- Download interrotto.
- Spazio insufficiente.
- Errore durante la sostituzione.
- Migrazione fallita.
- Nuova versione che non si avvia.
- Interruzione e successiva riapertura.
- Ripristino di eseguibile e schema dati compatibili.

Usa fault injection riproducibile dove utile. Non presentarla come prova di un’interruzione fisica dell’alimentazione.

5. MODIFICHE CONCORRENTI E CONSISTENZA

Completa la protezione della stessa chat aperta in più schede o utilizzata da più componenti.

Proteggi:
- Invio dei messaggi.
- Generazione e streaming.
- Salvataggio.
- Aggiornamento delle destinazioni.
- Trasferimento.
- Eliminazione.
- Migrazione e aggiornamento.

Usa identificativi stabili, revisioni e coordinamento adeguato all’architettura.

Evita:
- Sovrascritture silenziose.
- Messaggi duplicati.
- Perdita di messaggi.
- Ricomparsa di chat eliminate.
- Salvataggi su destinazioni ormai deselezionate.
- Eliminazione della sorgente mentre contiene modifiche non trasferite.

Le operazioni ripetute dopo un errore devono essere idempotenti.

Se una revisione è cambiata, gestisci esplicitamente il conflitto invece di sovrascriverla.

Verifica il comportamento sui filesystem supportati senza presumere che abbiano tutti le stesse garanzie di locking e sostituzione atomica.

6. MIGRAZIONI E TRASFERIMENTI INTERROTTI

Completa ripresa e recupero per:
- Modelli.
- Conversazioni.
- Memorie.
- Configurazioni interessate.

Mantieni deduplicazione e verifica della destinazione già implementate.

Registra lo stato necessario a riprendere l’operazione dopo un riavvio, senza salvare segreti nei log.

Prima di riprendere, verifica che sorgente e destinazione corrispondano ancora all’operazione originale.

Gestisci:
- File parziali.
- Sorgente modificata.
- Destinazione già presente.
- Conflitti di revisione.
- File corrotti.
- Unità scollegata.
- Spazio esaurito.
- Permessi mancanti.
- Cambio del percorso dell’unità.

Non eliminare la sorgente finché la destinazione non è completa, verificata e coerente.

Se copia e cancellazione hanno esiti diversi, mostra il risultato parziale e consenti il recupero.

7. CORREZIONE ESPLICITA: CHAT E MEMORIA ASSOCIATA

Questa precisazione integra le specifiche precedenti ed evita un’interpretazione troppo restrittiva.

Le destinazioni del menu chat e il pulsante “Aggiorna memoria” devono gestire:
- La conversazione persistente.
- I contenuti di memoria AI associati a quella conversazione.

Non limitare l’operazione allo spostamento della cronologia lasciando nella vecchia destinazione tutta la memoria associata.

Conserva però l’architettura che distingue cronologia e memorie:
- Non fondere i relativi archivi.
- Non eliminare memorie autonome o appartenenti ad altre chat.
- Mantieni riferimenti espliciti alla provenienza.
- Non stabilire l’appartenenza dalla somiglianza dei testi.

Per contenuti condivisi tra più chat, preserva il record e gestisci correttamente i riferimenti. Non cancellare informazioni ancora utilizzate da altre conversazioni.

Il Memory Manager deve continuare a funzionare indipendentemente.

8. MENU CHAT E DESTINAZIONI

Conserva il menu a tre puntini in alto a destra della conversazione, con:

[ ] Salva nel PC
[ ] Salva sulla chiavetta

[Aggiorna memoria]

--------------------

Elimina chat

Le caselle sono indipendenti. “Elimina chat” è l’ultima voce ed è rossa.

Le spunte devono mostrare la configurazione applicata. Le modifiche vengono applicate premendo “Aggiorna memoria”.

Distingui modifiche pendenti, operazione in corso, successo e risultato parziale.

Dopo l’applicazione, i messaggi e gli aggiornamenti di memoria successivi devono seguire automaticamente le destinazioni configurate.

COMPORTAMENTI OBBLIGATORI

Solo PC → sola chiavetta:
- Trasferisci chat e memoria associata pertinente.
- Verifica la destinazione.
- Solo dopo rimuovi le copie corrispondenti dal PC.

Sola chiavetta → solo PC:
- Stesso comportamento nel verso opposto.

Una destinazione → entrambe:
- Crea la copia mancante.
- Conserva identificativi e revisioni.
- Non duplicare la conversazione nella raccolta logica.
- Mantieni aggiornate entrambe le destinazioni.

Entrambe → una sola:
- Verifica la copia mantenuta.
- Rimuovi soltanto quella deselezionata, rispettando i riferimenti condivisi.

Nessuna destinazione:
- Chiedi conferma.
- Spiega che la chat resterà soltanto nella sessione e potrà andare persa alla chiusura.
- Dopo conferma rimuovi le copie persistenti raggiungibili e la memoria esclusivamente associata.
- Preserva memorie autonome e condivise.
- Interrompi la persistenza della conversazione.
- Se si annulla, conserva la configurazione precedente.

Con chiavetta assente, piena o non scrivibile:
- Non simulare il successo.
- Non eliminare la sorgente.
- Non salvare silenziosamente altrove.

Non dichiarare eliminate copie presenti su altri computer scollegati.

Mantieni la provenienza dei dati consultabile anche da tastiera e touch, oltre che al passaggio del mouse.

Rimuovi i vecchi controlli della chat sostituiti dal menu, evitando selettori duplicati o contraddittori.

9. ELIMINAZIONE CHAT

Mantieni la conferma con:
- Titolo “Eliminare questa chat?”
- “Annulla”
- “Elimina chat” in rosso.

Spiega quali destinazioni e dati vengono coinvolti.

Dopo conferma:
- Rimuovi la conversazione dalla cronologia.
- Elimina le copie raggiungibili.
- Aggiorna indici e riferimenti.
- Rimuovi la memoria esclusivamente associata.
- Preserva memorie autonome, condivise o appartenenti ad altre chat.

Gestisci la generazione in corso e le operazioni concorrenti.

In caso di errore o destinazione scollegata:
- Comunica l’esito parziale.
- Prevedi un nuovo tentativo.
- Evita reimportazioni involontarie di copie già marcate come eliminate.
- Non promettere cancellazioni da backup o computer non raggiungibili.

Annulla, Escape e chiusura della conferma non modificano i dati.

Il significato dell’azione distruttiva deve essere comprensibile anche senza distinguere i colori.

10. BACKEND INTEGRATO: COMPLETAMENTO

Conserva llama.cpp integrato e Ollama alternativo.

Per le nuove installazioni compatibili usa llama.cpp integrato come predefinito.

Nelle installazioni esistenti conserva il backend funzionante finché l’utente non sceglie di cambiarlo.

L’utilizzo normale non deve richiedere:
- Ollama installato globalmente.
- Compilazione manuale del runtime.
- Configurazione manuale di un server.

Mantieni runtime gestiti, verifica dell’integrità, API locali protette e ascolto soltanto su loopback.

Non esporre automaticamente il servizio sulla rete locale.

Completa la gestione dei modelli:
- Elenco e riconoscimento.
- Download.
- Importazione di file compatibili.
- Verifica del formato.
- Caricamento e scaricamento.
- Eliminazione con conferma e rispetto dei file condivisi.
- Stato, avanzamento ed errori.
- Chat template e parametri compatibili.

Non presumere che tutti i modelli Ollama siano riutilizzabili direttamente.

Prima di scaricare un modello alternativo, comunica motivo e dimensione. Non eliminare gli originali.

GPU:
- Implementa selezione delle build appropriate dove disponibili.
- Rileva le capacità hardware.
- Gestisci offload e limiti di memoria.
- Prevedi fallback CPU comprensibile.
- Non sovrascrivere i profili originali.
- Non installare o modificare automaticamente driver.
- Non dichiarare accelerazione attiva se l’inferenza sta usando la CPU.

MULTIMODALITÀ:
- Completa le capacità richieste e supportate dal runtime.
- Gestisci modelli e componenti aggiuntivi necessari.
- Verifica la compatibilità degli input.
- Non esporre come funzionanti controlli privi di implementazione.
- Preserva le funzionalità multimodali già disponibili con altri backend.

Le limitazioni devono essere visibili e documentate. Non considerare automaticamente sufficiente il solo runtime CPU per chiudere tutti i requisiti precedenti.

11. LOCALIZZAZIONE COMPLETA

Completa tutte le lingue già supportate per:
- Popup portable.
- Etichette.
- Menu chat.
- Conferme.
- Errori.
- Aggiornamenti e rollback.
- Migrazioni.
- Conflitti.
- Stati dei backend.
- Indicazioni sulla provenienza.

Usa il sistema di localizzazione esistente.

Controlla stringhe mancanti, placeholder, testi troncati e layout con traduzioni lunghe.

Non lasciare messaggi nuovi hardcoded in una sola lingua.

12. PORTABLE, POPUP E PRIVACY

Mantieni:
- Scelta della destinazione.
- Percorsi portabili.
- Bootstrap automatico delle piattaforme supportate.
- Memoria ibrida A → B → A.
- Adattamento hardware temporaneo.
- Chiusura coordinata.

L’unità portable deve contenere i componenti previsti:
- Applicazione e launcher.
- Runtime.
- Modelli.
- Impostazioni e profili portabili.
- Memorie portabili.
- Conversazioni, secondo le destinazioni scelte.

Le memorie locali del computer A devono rimanere su A quando si utilizza l’unità sul computer B. Tornando su A devono essere nuovamente disponibili insieme a quelle portabili.

Gestisci cambiamenti della lettera dell’unità e del percorso di montaggio.

Non promettere un eseguibile universale tra sistemi e architetture differenti.

Dopo la preparazione, la chat locale deve funzionare offline. Segnala le funzioni che richiedono Internet.

Verifica spazio, permessi e limiti del filesystem, incluso il limite dei singoli file di circa 4 GB su FAT32.

Non formattare automaticamente l’unità e non eliminare file estranei all’app.

ETICHETTA

Accanto all’opzione portable deve comparire sempre:
“Sperimentale”

Aggiungi:
“Compatibilità e affidabilità possono variare tra computer e unità USB. Leggi l’avviso prima di continuare.”

L’indicazione deve essere leggibile senza dipendere soltanto dal colore e senza richiedere il passaggio del mouse.

Prevedi “Informazioni e rischi” per riaprire l’avviso.

POPUP

Prima dell’attivazione, e prima di download o modifiche alla destinazione, deve comparire:

Titolo:
“Modalità portable — Funzione sperimentale”

Testo:

“La modalità portable consente di conservare applicazione, runtime, modelli e dati portabili su una chiavetta USB o un SSD esterno e utilizzarli su computer compatibili.

Questa funzione è sperimentale. Potrebbero verificarsi problemi di compatibilità, avvio, aggiornamento o salvataggio non ancora individuati.

Prima di continuare, considera questi limiti e rischi:

• Compatibilità tra computer
Il funzionamento dipende da sistema operativo, architettura, processore, RAM, GPU, VRAM, driver e autorizzazioni. Un’installazione funzionante su un computer potrebbe richiedere componenti diversi o non funzionare su un altro.

• Prestazioni e spazio
Chiavette lente, connessioni USB poco veloci e spazio insufficiente possono causare caricamenti lunghi, rallentamenti o errori. Un SSD esterno adeguato è generalmente preferibile per modelli grandi. Alcuni filesystem limitano la dimensione dei singoli file.

• Interruzioni e perdita dei dati
Scollegamenti, interruzioni degli aggiornamenti e mancanza di alimentazione possono causare salvataggi incompleti, danneggiamento o perdita di dati. Arresta l’app e utilizza la rimozione sicura prima di scollegare l’unità. Mantieni backup dei dati importanti.

• Usura e guasti
Scritture frequenti, usura e guasti del supporto possono compromettere i dati. La modalità portable non sostituisce un sistema di backup.

• Memorie locali e portabili
I dati salvati soltanto sul computer rimangono su quel computer. Su un altro computer vedrai i dati portabili e quelli locali di quel computer. Controlla le destinazioni prima di salvare o spostare i dati.

• Privacy e tracce
Chi può leggere l’unità potrebbe accedere ai dati non protetti. La modalità portable non garantisce anonimato o assenza di tracce: browser, sistema operativo e componenti possono conservare cronologia, cache o file temporanei. Evita computer non fidati per dati sensibili.

• Internet e uso offline
Preparazione iniziale e alcuni aggiornamenti richiedono Internet. L’uso offline è disponibile dopo aver predisposto i componenti necessari e soltanto per le funzioni supportate.

• Recupero e aggiornamenti
In caso di errore potrebbe essere necessario ripristinare un backup o scaricare nuovamente runtime e modelli. Le procedure di recupero riducono i rischi ma non garantiscono il recupero di ogni dato.”

Adatta eventuali dettagli al comportamento reale senza eliminare i rischi pertinenti.

Pulsanti esatti:
- “Continua comunque”
- “Annulla”

La conferma non deve aggirare errori tecnici bloccanti.

Annulla, chiusura ed Escape devono interrompere l’attivazione e ripristinare la selezione precedente senza modificare la destinazione o cancellare installazioni portable esistenti.

Non inserire accettazioni preselezionate.

Rendi l’avviso accessibile e tradotto, con focus corretto, testo scorrevole e pulsanti raggiungibili su schermi piccoli.

Le memorie risultavano non cifrate a riposo: verifica e documenta correttamente lo stato attuale. Non dichiarare cifratura, anonimato o assenza di tracce senza una reale implementazione e verifica.

13. SESSIONI E COMPOSIZIONE MESSAGGI

Preserva e verifica:
- Singola istanza per installazione.
- Secondo avvio che riapre l’istanza attiva.
- Heartbeat e gestione delle schede.
- Readiness del backend prima dell’apertura della chat.
- Refresh senza arresto involontario.
- Chiusura dell’ultima interfaccia con periodo di tolleranza.
- Arresto dei soli processi posseduti.
- Recupero dopo crash e lock obsoleti.
- Salvataggi e trasferimenti messi in sicurezza prima dell’arresto.
- Comando esplicito di uscita.

Non arrestare servizi Ollama esterni.

Non affidarti soltanto agli eventi di chiusura del browser. Gestisci e documenta i limiti relativi a sospensione delle schede, crash, sospensione del computer e riconnessioni.

Non dichiarare completata la preparazione alla rimozione finché i componenti dell’app stanno ancora scrivendo sull’unità.

Distingui la chiusura coordinata dell’app dall’espulsione effettuata dal sistema operativo.

Conserva:
- Invio per inviare.
- Maiusc+Invio per andare a capo.
- Gestione IME.
- Nessun invio vuoto o duplicato.
- Incolla multilinea senza invio automatico.
- Conservazione della bozza dopo un errore.
- Pulsante di invio utilizzabile anche da mobile.

Mostra e traduci:
“Invio per inviare · Maiusc+Invio per andare a capo”

14. INSTALLATORE, PACCHETTI E LICENZE

Aggiorna il vero installatore e il packaging, non soltanto il README.

Verifica:
- Installazione nuova.
- Aggiornamento dell’installazione esistente.
- Standard e portable.
- Backend integrato senza obbligo di Ollama globale.
- Compatibilità con Ollama esistente.
- Preservazione dei dati.
- Migrazione delle preferenze.
- Etichetta e popup sperimentale.
- Bootstrap automatico.
- Rollback.
- Collegamenti e launcher.

L’uso ordinario portable deve funzionare senza privilegi amministrativi sui sistemi supportati, salvo limitazioni concrete da documentare.

Non sovrascrivere profili, impostazioni, conversazioni o memorie durante l’aggiornamento.

Completa i pacchetti definitivi per le piattaforme effettivamente supportate.

Controlla dipendenze ridistribuite, licenze e avvisi richiesti.

Verifica integrità e provenienza dei componenti. Verifica le firme ufficiali quando disponibili, senza dichiarare verifiche impossibili o inesistenti.

Non distribuire credenziali, token o dati dei test.

15. TEST DI ACCETTAZIONE SUL CODICE FINALE

Esegui i test esistenti e quelli necessari alle modifiche.

Le verifiche devono coprire:
- Aggiornamenti e rollback applicazione+dati.
- Migrazione degli schemi.
- Operazioni interrotte.
- Modifiche concorrenti.
- Trasferimenti PC ↔ USB.
- Chat e memoria associata.
- Memorie autonome preservate.
- Destinazioni doppie.
- Nessuna destinazione.
- Eliminazioni complete e parziali.
- Backend e modelli.
- Sessioni.
- Popup.
- Editor.
- Traduzioni.
- Installazione e pacchetti.

Esegui nuove prove reali di inferenza sul codice finale per llama.cpp e per la compatibilità Ollama, dove eseguibile.

I test browser simulati restano utili, ma aggiungi prove end-to-end con backend reale per i flussi principali quando l’ambiente lo consente.

Controlla l’esito delle pipeline macOS: nel precedente rapporto erano ancora in coda. Non presentarle come superate prima di averne osservato il risultato.

Per ogni piattaforma distingui:
- Cross-compilazione.
- Test nativi.
- Bootstrap automatico.
- Inferenza reale CPU.
- Inferenza reale GPU.
- Trasferimenti simulati.
- Prove con unità fisiche.

Non richiedere indiscriminatamente hardware non disponibile per ogni verifica, ma non attribuire copertura a prove mai eseguite.

Se GPU, chiavette fisiche o interruzioni reali di alimentazione non sono verificabili, dichiaralo e usa test riproducibili appropriati per quanto verificabile.

Una simulazione non sostituisce automaticamente una verifica obbligatoria su hardware reale. Mantieni esplicito l’eventuale requisito non verificato.

Correggi gli errori bloccanti prima del rilascio.

16. README, GUIDE E AUDIT

Aggiorna documentazione, changelog e audit tecnico in base al comportamento reale.

Includi tutte le modifiche di questa continuazione e delle specifiche precedenti:
- Backend.
- Installazione.
- Portable.
- Rischi e popup.
- Memoria ibrida.
- Menu chat.
- Trasferimento di chat e memoria associata.
- Protezione delle memorie indipendenti.
- Eliminazione.
- Invio/Maiusc+Invio.
- Aggiornamenti.
- Rollback.
- Backup e recupero.
- Piattaforme.
- Limiti e risoluzione dei problemi.

Documenta anche:
- Componenti inclusi e download iniziali.
- Preparazione e uso offline.
- Provenienza dei dati.
- Comportamento su computer differenti.
- Salvataggio su entrambe le destinazioni.
- Nessuna destinazione selezionata.
- Limiti delle copie scollegate e dei backup.
- Arresto e rimozione sicura.

Allinea versione, comandi, percorsi e immagini al comportamento reale.

Non lasciare istruzioni obsolete o promesse non supportate.

17. PUBBLICAZIONE STABILE

La pubblicazione stabile delle modifiche descritte è già autorizzata.

Non mantenere la PR in bozza per inerzia: completa il lavoro necessario e, quando verificato:
- Aggiorna la PR pertinente.
- Rendila pronta.
- Esegui i controlli richiesti.
- Procedi al merge secondo permessi e protezioni.
- Aggiorna versione, tag e changelog.
- Pubblica la release stabile.
- Allega installer e pacchetti verificati.
- Aggiorna download e canale stabile.
- Controlla che i file pubblicati corrispondano agli artefatti verificati.

Non fermarti a una prerelease o a un rapporto quando gli interventi necessari sono ancora eseguibili.

Non chiedere un’ulteriore conferma per il normale rilascio già autorizzato.

La modalità portable deve restare etichettata “Sperimentale” anche nella release stabile.

Non aggirare protezioni del repository e non pubblicare con blocchi noti di integrità dei dati, rollback o installazione.

Non distribuire per una piattaforma un pacchetto dichiarato supportato se il relativo percorso d’installazione è noto come incompleto.

Se mancano permessi, credenziali o infrastruttura indispensabile:
- Completa tutto ciò che è eseguibile.
- Prepara gli artefatti verificati.
- Identifica esattamente il blocco.
- Non dichiarare pubblicata una release inesistente.

18. CHECK GENERALE FINALE OBBLIGATORIO

Confronta tutte le specifiche attuali e precedenti disponibili con le funzioni realmente implementate.

Verifica insieme:
- Codice.
- Installatore e launcher.
- Pacchetti.
- Interfaccia e traduzioni.
- README e guide.
- Test.
- Release.

Individua parti mancanti, regressioni ed errori. Correggili e ripeti le verifiche interessate.

Non rimuovere o ridurre requisiti soltanto per poter dichiarare il lavoro concluso.

Nel rapporto finale indica:
- Versione.
- Commit finale.
- PR e stato del merge.
- Funzionalità completate rispetto al rapporto precedente.
- Esito di aggiornamenti e rollback dei dati.
- Test e ambiente delle prove.
- Piattaforme realmente verificate.
- Artefatti prodotti e pubblicati.
- Collegamento alla release stabile, se esiste.
- Eventuali limiti o impedimenti residui.

Non dichiarare completato ciò che è soltanto predisposto, simulato o documentato.

19. CONTINUITÀ DEL LAVORO E DICHIARAZIONE “TASK FINITA”

Tutti i punti precedenti rimangono obbligatori. Questa sezione aggiunge regole di esecuzione e non sostituisce, riassume o riduce le specifiche tecniche.

Continua autonomamente finché rimangono attività obbligatorie pertinenti ed eseguibili.

Non interrompere il lavoro dopo una singola implementazione o verifica per limitarti a elencare ciò che manca, se puoi ancora procedere.

Mantieni una checklist persistente nel repository con:
- Requisito.
- Stato dell’implementazione.
- Verifiche eseguite e relativo commit.
- Problemi ancora aperti.
- Prossimo intervento necessario.

Dopo ogni gruppo di modifiche:
1. Esegui le verifiche pertinenti.
2. Correggi i problemi riscontrati.
3. Aggiorna la checklist.
4. Prosegui con il requisito successivo.

Invia aggiornamenti intermedi senza considerarli conclusioni del lavoro.

Non aggiungere continuamente funzionalità facoltative: il completamento riguarda le specifiche concordate e le correzioni necessarie per soddisfarle.

CONDIZIONE DI COMPLETAMENTO

Puoi scrivere “TASK FINITA” soltanto quando:
- Tutti i requisiti obbligatori sono implementati.
- Nessuna funzionalità richiesta è stata rimossa o ridotta.
- Non rimangono errori bloccanti conosciuti.
- Le verifiche necessarie sul codice finale sono superate.
- Installatore e pacchetti sono pronti e verificati.
- Documentazione e traduzioni sono aggiornate.
- Il controllo generale finale è completato.
- La pubblicazione stabile autorizzata è realmente avvenuta.
- Gli artefatti pubblicati sono stati controllati.

Non segnare come completati requisiti soltanto simulati, documentati, nascosti nell’interfaccia o disabilitati.

Un requisito obbligatorio non verificabile non diventa automaticamente completato.

IMPEDIMENTI E LIMITI DI SESSIONE

Se incontri un impedimento concreto:
- Cerca alternative appropriate che soddisfino realmente il requisito.
- Completa prima tutte le attività indipendenti eseguibili.
- Non ripetere indefinitamente tentativi identici.
- Registra il blocco e il minimo intervento necessario.

Se devi interromperti per permessi, credenziali, hardware, infrastruttura, informazioni indispensabili o limiti della sessione, salva un checkpoint con:
- Branch.
- Commit.
- Checklist aggiornata.
- Modifiche ancora non salvate, se presenti.
- Test eseguiti.
- Operazioni pendenti.
- Prossimo passo concreto.
- Impedimento e azione necessaria per superarlo.

In questi casi dichiara:
“TASK BLOCCATA”
oppure:
“TASK INCOMPLETA — CHECKPOINT SALVATO”

Non scrivere “TASK FINITA”.

Non chiedere nuovamente autorizzazioni già concesse e non aggirare protezioni.

RESOCONTO CONCLUSIVO

Soltanto a completamento effettivo scrivi:

“TASK FINITA”

Accompagna questa dicitura con:
- Versione e commit finale.
- PR e stato del merge.
- Collegamento alla release stabile.
- Artefatti pubblicati.
- Risultati delle verifiche.
- Eventuali limiti operativi documentati che non contraddicano i requisiti completati.

Non dichiarare il completamento soltanto perché hai esaurito il tempo della sessione.