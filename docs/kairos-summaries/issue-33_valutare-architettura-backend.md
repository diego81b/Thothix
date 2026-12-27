# Issue #33: valutazione dell'architettura del backend

Questo documento registra il run dell'issue #33, chiuso il 2026-12-27. Il run ha prodotto un documento di valutazione, `docs/BACKEND_ARCHITECTURE_REVIEW.md`, senza modifiche al codice. Il documento è nel working tree e non è committato. Il repository è pubblico e i difetti di sicurezza descritti non sono ancora corretti: questo riepilogo li riporta per categoria, senza passi di riproduzione né valori di segreti.

## Obiettivo

La issue chiede se l'architettura del backend Go è valida e se vale la pena aprire una issue di ispezione. La risposta passa per sette domande: se la separazione a livelli di `users` è il modello per gli altri moduli; dove stanno logica e accesso ai dati; se l'autenticazione si può sostituire senza toccare i moduli di dominio; se esiste un solo punto di controllo dei permessi; se il modello dati è coerente; se errori, transazioni e configurazione sono uniformi; cosa si può testare oggi. Nessun endpoint, tabella o contratto cambia.

## Esito

La divisione in moduli va tenuta. I difetti stanno nelle regole di permesso, nei dati e nella gestione dell'identità, non nella forma delle cartelle.

Il problema più urgente è di autenticazione: l'API accetta richieste che dovrebbero essere respinte. La issue #16 è riaperta per tracciarlo, e la correzione va fatta prima della #31. Sostituire Clerk oggi tocca anche `chat` e `message`, perché l'identità esterna arriva fino a quei moduli. La #31 è fattibile senza ristrutturare, ma diventa più piccola se prima si introduce un confine che passi ai moduli solo l'identificativo interno.

La #29 non è pronta. Progetti e membri non sono implementati, l'elenco dei canali risponde con errore e la definizione di canale privato è doppia.

Nel documento i problemi sono numerati P1-P18 e le issue di follow-up F1-F9; qui li richiamo per numero. Le prove sono marcate: `[eseguito]` per un comportamento riprodotto, `[dal codice]` per una deduzione dalla lettura.

## Decisioni

Prima le decisioni che cambiano il perimetro.

- **Autenticazione (D4).** La correzione del difetto di autenticazione (F1) si traccia subito riaprendo la #16 e va fatta prima della #31. Le altre issue di follow-up restano solo elencate nel documento, senza aprirle su GitHub.
- **Canale privato (D5).** Un canale è privato per un campo esplicito scelto alla creazione. Oggi il codice usa due regole insieme: l'appartenenza a un progetto per il dettaglio e la presenza di membri per l'elenco. Si contraddicono, perché con la seconda il primo ingresso rende privato un canale pubblico. La regola si applica nella #29.

Le altre scelte. Per `chat`, `message` e `project` si usa un servizio leggero (D2): handler per HTTP, service che restituisce valore ed errore, nessun livello repository e nessun meccanismo `Response` come in `users`. Copiare lo stile di `users` costerebbe circa 950 righe per cinque operazioni su una tabella. Le correzioni dell'identificativo utente (F3) e delle regole di permesso (F2) restano due issue separate, da chiudere insieme e prima della #31 (D3). Correggere solo l'identificativo attiverebbe regole sbagliate che oggi sono nascoste.

## Cosa è stato scritto

Un solo file nuovo, `docs/BACKEND_ARCHITECTURE_REVIEW.md`, con le risposte alle sette domande, i problemi classificati, il verdetto per modulo, le issue di follow-up e il modello dati proposto. Nessuna voce in CHANGELOG e nessuna modifica a README o alla documentazione dell'API, perché la issue non le richiede. Nessun file di codice è stato toccato.

## Problemi emersi

- **Autenticazione, critico, aperto.** Un difetto lascia passare richieste senza autenticazione valida. Correzione in F1, tracciata dalla #16. La verifica dei webhook di Clerk dipende dalla configurazione e va sistemata nella stessa issue.
- **Autorizzazione, alto, aperto.** Undici regole di permesso sono sbagliate o mancanti (P3). Vanno corrette insieme alla correzione dell'identificativo utente o prima (F2).
- **Identificativo utente nei permessi, alto, bloccante.** I controlli cercano l'utente con un identificativo diverso da quello usato nella tabella, quindi le route protette respingono ogni utente sincronizzato. Correzione in F3.
- **Modello dati, bloccante per #29 e #20.** I riferimenti tra tabelle sono di tipo diverso dalle chiavi e non hanno vincoli. Elenco canali e messaggi falliscono. Correzione in F4, prima della #20.
- **Progetti e membri, bloccante per #29.** Sono segnaposto, e manca una route per invitare qualcuno in un canale. Correzione in F6.
- **Chat e messaggi, bloccante per #29.** Le letture di canali e messaggi falliscono, e la logica sta negli handler senza test. Correzione in F5.
- **Configurazione, da sistemare prima della produzione.** Il sorgente contiene una credenziale di default del database: il valore non è riportato qui. Swagger è esposto anche in produzione e le origini CORS sono fisse nel codice. Correzione in F8.

## Verdetto per modulo

Da correggere: `users`, `message`, i permessi, `shared/router`, `config`, `database` e `common/models`. Da rifare: `chat`, `project` e l'autenticazione. Da tenere: il formato delle risposte in `shared/dto` e i test su PostgreSQL reale in `shared/testing`.

## Verifiche

- Le risposte, la classificazione, il verdetto e l'elenco delle issue sono stati verificati leggendo il documento. I criteri della issue non hanno un test automatico.
- I comportamenti marcati `[eseguito]` sono stati riprodotti il 2026-12-27 sul commit `2408890`, in una copia di prova con PostgreSQL 17.12 fuori dal repository, con lo schema generato dai modelli attuali.
- Dei test del repository passano quelli di `users` e del formato delle risposte. La suite completa non è stata eseguita. I test verdi non vedono i difetti sui permessi, perché il router di test salta autenticazione e permessi.
- Il documento è stato approvato al gate di documentazione e scritto.

## Aperto

- **Ambienti raggiungibili dall'esterno.** Non verificato. Da questo dipende quanto è urgente F1.
- **Credenziale di default.** Verificare se è mai stata usata in un ambiente reale. In quel caso va ruotata, e il valore va rimosso dal sorgente.
- **Schema dei database esistenti.** Non verificato: la valutazione usa i modelli Go, cioè lo schema che la #20 creerà.
- **Da decidere nella #29:** quale ruolo di progetto conta, se un esterno membro di un progetto può leggerlo, e le regole del canale privato (D5).
- **Da decidere nella #31:** l'unicità dell'email e la creazione del primo accesso quando due richieste arrivano insieme. Il documento raccomanda un indice unico su emittente e soggetto.
- **Documentazione del repository.** `backend/RBAC_SIMPLIFIED.md` e `docs/DB_MIGRATION.md` descrivono regole e colonne che il codice non ha. Il documento segue il codice, e i due file si correggono nella #6.
- **Commit.** Il documento non è ancora committato.

## Rischi accettati

- Lo schema reale dei database non è verificato. Il documento chiede di verificarlo prima della #20.
- Le due documentazioni errate del repository restano tali fino alla #6.

## Fasi non eseguite

Il run ha coperto backend, database e autenticazione come analisi, senza modificare codice. Non ci sono state implementazione, revisione del codice, revisione di sicurezza, QA, pianificazione del rilascio né deployment: per una issue di sola analisi non c'era nulla da implementare o rilasciare. Non compare un file di revisione di sicurezza: i difetti di sicurezza sono quelli emersi dalla lettura del codice.
