# Valutazione dell'architettura del backend

Questo documento risponde alle sette domande della issue #33 sul backend Go. Descrive il codice al commit `2408890`, verificato il 2026-12-27. Non modifica il codice: le correzioni sono elencate come issue di follow-up.

## Esito in breve

La divisione in moduli va tenuta. I difetti stanno nelle regole e nei dati, non nella forma delle cartelle.

- **Primo problema: i permessi cercano l'utente con l'ID sbagliato (P1).** Ogni utente sincronizzato riceve 403 o 500, admin compresi. Blocca #29 e #31. Si corregge con F3, insieme alle regole di permesso di F2: correggere solo l'ID attiverebbe regole sbagliate (P3).
- **Più urgente di tutto: l'autenticazione si aggira (P2, riprodotto).** Senza un token valido l'API legge, modifica e cancella gli utenti. La correzione è F1, tracciata dalla issue #16 riaperta, e va fatta prima di #31. Fino ad allora l'API non va esposta fuori dalla macchina di sviluppo. Questo documento non verifica quali ambienti sono raggiungibili dall'esterno.
- **#31 è fattibile senza ristrutturare**, ma sostituire Clerk oggi obbliga a toccare anche `chat` e `message`. Se F3 è fatta prima, quella modifica esce dall'ambito.
- **#29 non è pronta.** Progetti e membri non sono implementati, l'elenco dei canali risponde 500 a ogni ruolo e la definizione di canale privato è doppia. Dipende da F2, F4, F5 e F6.

**Come leggere le prove.** `[eseguito]` indica un comportamento riprodotto il 2026-12-27 sul commit `2408890`, con un test su un database PostgreSQL 17.12 usa e getta, fuori dal repository. Lo schema era quello generato da GORM dai modelli attuali, cioè quello che #20 creerà. Lo schema dei database già esistenti non è verificato. `[dal codice]` indica una deduzione dalla lettura del codice. I percorsi sono relativi a `backend/internal/`, salvo quelli che iniziano con `backend/`, `docs/`, `scripts/` o `.github/`, che partono dalla radice del repository. I numeri `#N` sono issue GitHub del repository.

## Selected Option

La scelta riguarda la forma da dare a `chat`, `message` e `project`.

| Opzione | Cosa comporta | Pro | Contro |
|---------|---------------|-----|--------|
| A. Copiare `users` per intero | service, interfaccia, mapper, tipi di risposta per ogni operazione, `Response/Validation` | un solo stile | circa 950 righe di produzione per cinque operazioni su una tabella; gli errori del database passano da `panic` |
| **B. Service leggero** | handler per HTTP, service per regole, query e transazioni; il service restituisce `(valore, error)`; permessi in un solo pacchetto | regole testabili, poco codice, Go idiomatico | per un periodo convivono due stili di service |
| C. Lasciare tutto negli handler | si correggono solo i difetti | costo minimo oggi | #29 aggiunge regole proprio dove oggi sono sparse e senza test |

**Scelta: B.** #29 è fatta di regole per ruolo, e una regola dentro un handler si prova solo passando da HTTP. A risolve lo stesso problema con molto più codice. C lascia la causa delle regole divergenti. Il service nasce quando si tocca il modulo, senza una migrazione dedicata. Un livello repository non serve: c'è un solo database e i test usano già PostgreSQL vero.

Non esiste un documento dei requisiti: i requisiti sono i criteri di accettazione della #33.

## Risposte alle domande

Le sette domande sono quelle della issue #33.

### 1. La separazione a livelli di `users` è il modello per gli altri moduli?

**In parte: va copiato il service, non il resto.**

Da tenere:
- L'handler si occupa solo di HTTP e il service contiene regole e query (`users/handlers/user_handler.go:134`, `users/service/user_service.go:129`).
- Il DTO separato dal modello evita di esporre le colonne del database (`users/dto/user_domain.go:11`).

Da non replicare a questa scala:
- **`Response`, `Exceptional`, `Validation`** (`shared/dto/common_dto.go:36-192`). Il service lancia `panic` per un normale errore del database (`users/service/user_service.go:45`, `:109`, `:159`) e `Try` lo ricattura (`common_dto.go:144`). In Go basta restituire `error`.
- **Un tipo di risposta per ogni operazione** (`users/dto/user_response.go:11-77`): sono involucri dello stesso tipo generico.
- **Interfaccia e mapper obbligatori** (`users/service/user_service_interface.go:10`, `users/mappers/user_mapper.go:12`). L'interfaccia ha senso solo dove un test usa un mock; per il mapper basta una funzione.

Il service usa `*gorm.DB` direttamente (`users/service/user_service.go:14`). A questa scala va bene.

### 2. Dove stanno logica di business e accesso ai dati negli altri moduli?

**Tutto negli handler, oppure da nessuna parte.**

| Modulo | Dove sta la logica | Prove |
|--------|--------------------|-------|
| `chat` | handler: SQL scritto a mano, permessi e regole insieme | `chat/handlers/channel_handler.go:51-80`, `:118-134`, `:229-245` |
| `message` | handler: paginazione, permessi e query insieme | `message/handlers/message_handler.go:48-84`, `:125-146` |
| `project` | non esiste: tutte e 7 le operazioni rispondono con un testo segnaposto | `project/handlers/project_handler.go:28-127` |

La conseguenza è concreta. Senza creazione dei progetti (`project_handler.go:43`) la tabella resta vuota, e creare un canale richiede un progetto esistente (`channel_handler.go:123-128`). Usando solo l'API, oggi nessuno può creare un canale. `[dal codice]`

La lettura dei dati è rotta anche con dati presenti:
- Gli handler caricano le relazioni `Project` e `Sender`, che nei modelli non esistono (`channel_handler.go:53`, `:185`; `message_handler.go:77`). GORM risponde «unsupported relations for schema». L'elenco canali per admin e l'elenco messaggi danno 500, il dettaglio canale dà 404. `[eseguito]`
- Per gli utenti normali ed esterni l'elenco canali dà 500 per un'altra causa: confronta colonne `uuid` e `text` (domanda 5). `[eseguito]`

### 3. L'autenticazione è isolata abbastanza da sostituire Clerk senza toccare i moduli di dominio?

**No. La libreria è isolata, l'identità che produce no.**

- L'SDK è importato in un solo file (`shared/middleware/clerk_auth.go:14-16`).
- La chiave `clerk_user_id` è letta in 14 punti di 5 file: 4 in `middleware/rbac.go`, 4 in `chat`, 3 in `message`, 2 in `shared/handlers/auth.go`, 1 in `shared/middleware/context.go:18`.
- Clerk compare nel modello utente (`users/domain/user.go:14`, `:29-41`), nei DTO, nel mapper e nel service. Il service importa il middleware solo per il tipo del webhook (`users/service/user_service.go:7`, `:287`).

**Confine consigliato.** Il middleware verifica il token, trova o crea l'utente e mette nel contesto solo l'ID interno. Gli altri moduli lo leggono con un'unica funzione e non sanno quale provider c'è dietro. Se questo confine nasce prima della #31 (F3), la sostituzione resta fuori da `chat` e `message`.

**Due precisazioni per la #31:**
- Cita hook di GORM da aggiornare, ma non esistono. `SetUserContext` scrive un valore che nessuno legge (`shared/middleware/context.go:12-25`): si può eliminare.
- La creazione al primo accesso deve reggere due richieste contemporanee dello stesso utente. Serve l'indice unico su issuer e subject, con un inserimento che gestisce il conflitto.

### 4. Autorizzazione: esiste un solo punto di controllo dei permessi?

**No.** Le regole stanno quasi tutte in `HasUserPermission` (`shared/models/permissions.go:139-218`), ma vengono applicate in quattro modi:

1. Middleware sulle route (`shared/router/router.go:66-93`).
2. Un secondo controllo uguale dentro gli handler (`message_handler.go:61-66`, `channel_handler.go:118`, `:179`).
3. Regole proprie degli handler (`channel_handler.go:51-80` per l'elenco, `:229-245` per l'ingresso nel canale).
4. Nessun controllo: route degli utenti (`users/handlers/routes.go:15-19`, coperte da #26) ed elenco progetti (`router.go:78`).

Inoltre `HasUserPermission` restituisce solo vero o falso: un database irraggiungibile diventa un «403 permesso negato» (`permissions.go:141-144`). Il comportamento è prudente, ma nasconde il guasto.

**Punto unico consigliato:** un pacchetto di autorizzazione che risponda sia «questo utente può fare questa azione su questa risorsa?» sia «quali risorse vede?», usato da route ed elenchi. Oggi le due risposte divergono. Un utente esterno trova un canale nell'elenco e riceve 403 quando lo apre. `[eseguito, con i tipi delle colonne corretti nel test]`

### 5. Il modello dati è coerente?

**No. Le entità sono quelle giuste, i collegamenti no.** Il dettaglio delle tabelle è in [Data Model](#data-model).

- **Tipi diversi.** Le chiavi sono `uuid` (`common/models/base.go:9`), i riferimenti sono `text` (`chat/domain/channel.go:11`, `:25-26`; `project/domain/project.go:20-21`; `message/domain/message.go:10-12`). PostgreSQL rifiuta il confronto: «operator does not exist: uuid = text». `[eseguito]`
- **Nessuna chiave esterna.** Cancellando un utente, la sua riga in `project_members` resta orfana. `[eseguito]`
- **Nessuna unicità sulle appartenenze.** Due richieste contemporanee possono iscrivere due volte lo stesso utente, perché il controllo è una lettura seguita da un inserimento (`channel_handler.go:247-260`). `[dal codice]`
- **Due definizioni di canale privato.** Per il dettaglio e l'invio è privato se ha un progetto (`permissions.go:174`, `channel.go:18`). Per l'elenco è privato se ha membri (`channel_handler.go:59-75`). Il progetto è obbligatorio alla creazione (`chat/dto/channel_dto.go:18`), quindi con la prima regola nessun canale è mai pubblico.
- **La definizione basata sui membri si contraddice.** Il primo utente che entra in un canale pubblico lo rende privato e lo toglie dall'elenco degli altri. `[eseguito, con i tipi corretti nel test]` Serve un campo esplicito. La scelta spetta a #29; questo documento raccomanda il campo esplicito.
- **Tre posti per i ruoli, uno solo usato.** I controlli leggono `users.system_role`. Ignorano `user_roles` (`permissions.go:228`) e `project_members.role` (`project.go:22`).
- **Messaggi senza destinazione certa.** `channel_id` e `receiver_id` sono entrambi facoltativi e nulla impone di averne esattamente uno (`message/domain/message.go:11-12`).

### 6. Gestione errori, transazioni e configurazione sono uniformi?

**Errori: no.** `users` risponde con `success`, `error`, `message` (`shared/dto/common_dto.go:253`); `chat`, `message`, `roles` e i permessi rispondono con il solo `error` (`channel_handler.go:54`, `middleware/rbac.go:32`). Altri difetti:
- Gli errori 500 di `users` e `/auth` mostrano al client il testo del database (`common_dto.go:264-270`). `[eseguito]`
- Un ID malformato dà 500 invece di 400 o 404 (`user_service.go:41-45`). `[eseguito]`
- Alcuni errori vengono ignorati: il conteggio dei messaggi (`message_handler.go:74`) e le riletture dopo il salvataggio (`channel_handler.go:148`, `message_handler.go:152`, `:208`).
- Le regole `validate:` dei DTO utente non vengono eseguite (`users/dto/user_request.go:9`): l'API accetta l'email `notanemail`. `[eseguito]` La #4 copre già la validazione.

**Transazioni: assenti in produzione.** L'unico `Begin` è nei test (`shared/testing/testcontainers.go:136`). Oggi ogni operazione scrive una sola riga, quindi non è un difetto attivo. Lo diventa quando creare un progetto dovrà anche iscrivere chi lo crea.

**Configurazione: centralizzata ma permissiva** (`config/config.go:22-48`).
- Ogni valore mancante riceve un default, anche in produzione. Per la chiave di Clerk c'è solo un avviso nel log.
- Il codice sorgente contiene una password di default per il database (`config/config.go:32`). Va rimossa, e cambiata ovunque qualcuno la usi davvero.
- TLS verso il database è disattivato in modo fisso (`database/database.go:16`).
- Origini CORS e indirizzo di Swagger sono scritti nel codice (`shared/middleware/cors.go:11-15`, `router.go:33`). Swagger è pubblico anche in produzione (`router.go:34`).

### 7. Cosa è testabile oggi e cosa no?

| Area | Oggi | Prove |
|------|------|-------|
| `users`: dominio, DTO, mapper, handler, service, e2e | testata, tutti i test passano `[eseguito]`; i test del service avviano PostgreSQL, quindi serve Docker | `users/service/user_service_test.go:21` |
| Formato delle risposte | testato, passa `[eseguito]` | `shared/dto/result_test.go` |
| Permessi (`rbac.go`, `permissions.go`) | nessun test, ma testabili subito: ricevono `db` come parametro | `middleware/rbac.go:13`, `permissions.go:139` |
| `chat`, `message` | nessun test; provabili solo via HTTP con database | `channel_handler.go:16-22` |
| `project` | nulla da provare | `project_handler.go:28-127` |
| Autenticazione | nessun test; `Setup` crea il middleware di Clerk al suo interno e non accetta un sostituto | `router.go:59` |
| Route con permessi reali | non coperte: `SetupTestRouter` riscrive l'elenco delle route senza controlli di permesso | `router.go:105-164` |

I test verdi non vedono i difetti P1-P3 perché il router di test inserisce un utente fittizio e salta autenticazione e permessi (`router.go:118-123`).

Attenzione ai comandi locali: `npm test` esegue solo i moduli in `knownDomains`, cioè `users`, più tre cartelle di `shared` (`scripts/dev.mjs`, `getDomainConfig` e `getTestConfig`). Test nuovi in `middleware`, `shared/models`, `chat`, `message` o `project` non partirebbero. La CI invece esegue `go test ./...` (`.github/workflows/ci.yml:64`).

## Problemi e classificazione

**Blocca** significa che la issue non raggiunge i suoi criteri, oppure rende sfruttabile un difetto, se il problema non si risolve prima o al suo interno.

### Bloccano #29 o #31

| ID | Problema | Blocca | Prova | Si risolve in |
|----|----------|--------|-------|---------------|
| **P1** | **I permessi cercano l'utente con l'ID sbagliato.** Passano l'ID di Clerk (`rbac.go:15`, `:31`) a una query su `users.id` (`permissions.go:132`), che contiene un UUID generato (`users/mappers/user_mapper.go:120`). Ogni utente sincronizzato riceve 403 o 500, admin compresi. Anche `/auth/me` dà 500 (`shared/handlers/auth.go:129`). Impatto: le route protette respingono ogni utente sincronizzato | #29, #31 | `[eseguito]` | F3 |
| **P2** | **L'autenticazione si aggira con un token non valido.** Quando la verifica del token fallisce, il middleware non ferma la richiesta (`clerk_auth.go:97-98`), e l'handler viene eseguito comunque. Così le cinque route utenti e l'elenco progetti hanno risposto con dati, e una cancellazione di utente è andata a buon fine. `chat` e `message` rispondono 401 grazie al proprio controllo. Il webhook di Clerk ha un difetto analogo: se il suo segreto non è configurato, la verifica della firma non protegge, e il webhook può alterare gli utenti (`clerk_auth.go:235`, `:241`; `config/config.go:35`, `:44`). Impatto: lettura, modifica e cancellazione di utenti senza autenticazione valida | #31 | `[eseguito]` | F1: ogni verifica fallita ferma la richiesta, e il webhook rifiuta tutto se manca il segreto |
| **P3** | **Regole di permesso sbagliate o mancanti**, in parte nascoste da P1. Elenco nella sezione seguente | #29, #31 | vedi elenco | F2 |
| **P4** | **Elenco canali, dettaglio canale ed elenco messaggi non funzionano**, per relazioni inesistenti nei modelli e confronto fra tipi diversi (domande 2 e 5) | #29 | `[eseguito]` | F5 |
| **P5** | **I riferimenti fra tabelle sono `text`, senza chiavi esterne né unicità** (domanda 5). La #20 creerebbe le tabelle così | #29 | `[eseguito]` | F4 |
| **P6** | **Progetti e membri non esistono.** Manca anche un modo per invitare qualcuno in un canale: non c'è una route (`router.go:87-93`) | #29 | `[dal codice]` | F6 |
| **P7** | **L'identità di Clerk arriva fino a `chat`, `message` e `users`** (domanda 3) | #31 | `[dal codice]` | F3 e #31 |

### Regole di permesso sbagliate o mancanti (P3)

**Vanno corrette insieme alla correzione dell'ID (P1), o prima.** Oggi P1 respinge quasi tutti: correggere solo l'ID attiverebbe queste regole sbagliate.

| ID | Regola | Effetto | Prova |
|----|--------|---------|-------|
| P3.1 | Modificare un progetto richiede solo l'accesso in lettura (`router.go:81`) | ogni membro potrà modificarlo appena l'operazione esisterà | `[eseguito]`, il controllo lascia passare |
| P3.2 | L'ingresso in un canale legge `IsPrivate` senza calcolarlo (`channel_handler.go:216`, `:230`). Il campo non è salvato (`channel.go:12`), quindi vale sempre falso | ogni membro del progetto entra nei canali privati senza invito e ne può leggere e scrivere i messaggi | `[eseguito]` |
| P3.3 | Un utente esterno entra in qualsiasi canale, senza controllo sul progetto (`channel_handler.go:236-237`) | viene iscritto, poi riceve 403 sui messaggi; la sua iscrizione altera l'elenco degli altri | `[eseguito]` |
| P3.4 | Due definizioni di canale privato: `permissions.go:174` e `channel_handler.go:59-75` | elenco e accesso danno risposte opposte | `[eseguito]` |
| P3.5 | La richiesta «canale privato» alla creazione viene ignorata (`chat/dto/channel_dto.go:19`, `channel_handler.go:137-140`) | chi crea non diventa membro e la scelta si perde | `[eseguito]` |
| P3.6 | Assegnare un ruolo non ha effetto: scrive in `user_roles` (`shared/handlers/roles.go:40-47`), i controlli leggono `users.system_role` (`permissions.go:132`). Accetta anche ruoli e utenti inesistenti | un admin crede di aver cambiato un permesso; lo stesso vale per la revoca (`roles.go:92`) | `[eseguito]` per l'assegnazione |
| P3.7 | Nessuna operazione scrive `users.system_role` | il primo admin si crea solo con SQL. La #31 risolve leggendo il ruolo dal token | `[dal codice]` |
| P3.8 | Un esterno membro di un progetto non può leggerlo: gli manca il permesso (`permissions.go:88-92`), mentre `permissions.go:214` lo prevede | regola contraddittoria, da decidere nella #29 | `[eseguito]` |
| P3.9 | L'elenco progetti non ha controlli né filtro (`router.go:78`) | innocuo finché è un segnaposto; F6 deve filtrare per appartenenza | `[dal codice]` |
| P3.10 | Le route degli utenti non controllano il ruolo (`users/handlers/routes.go:15-19`) | già coperto da #26 | `[eseguito]` |
| P3.11 | Il ruolo nel progetto esiste (`project.go:22`) ma nessuno lo legge | la #29 parla di accesso «secondo il ruolo» e deve scegliere quale ruolo conta | `[dal codice]` |

### Da fare dopo

| ID | Problema | Riferimenti | Si risolve in |
|----|----------|-------------|---------------|
| P8 | Due formati di errore, dettagli del database mostrati al client, ID malformati che danno 500, errori ignorati | domanda 6 | F7 |
| P9 | Configurazione permissiva in produzione: valori mancanti con default anche in produzione; password di default del database nel codice sorgente (`config/config.go:32`); TLS del database spento (`database/database.go:16`); CORS e Swagger fissi, e Swagger pubblico anche in produzione (`shared/middleware/cors.go:11-15`, `router.go:33-34`) | domanda 6 | F8, prima di #23 e #25 |
| P10 | Doppio elenco di route per i test, autenticazione non sostituibile, comandi locali che ignorano i nuovi moduli | domanda 7 | F9, meglio insieme a #31 |
| P11 | Validazione dichiarata ma non eseguita; `first_name` e `last_name` accettati e scartati | `users/dto/user_request.go:8-24`, `user_mapper.go:67-72` | #4 |
| P12 | `chat` e `message` restituiscono i modelli del database, i loro DTO di risposta non sono usati; due stili di paginazione (`limit` e `per_page`); elenco utenti senza ordinamento, quindi pagine instabili | `channel_handler.go:89`, `message_handler.go:55`, `:220`, `user_service.go:116` | F5 per la chat, F7 per il resto |
| P13 | Nessuna transazione | domanda 6 | F6, dove serve la prima |
| P14 | Service di `users` basato su `panic` e `Response` | domanda 1 | nessuna issue: non estenderlo e semplificare quando si tocca |

### Trascurabili

| ID | Problema | Motivo |
|----|----------|--------|
| P15 | Difetti della sincronizzazione Clerk: il webhook risponde successo senza salvare (`user_service.go:287-329`); nome e username restano vuoti perché i tipi non coincidono (`auth.go:62-78`, `clerk_auth.go:70-78`); la sincronizzazione va in errore senza email o immagine (`auth.go:83`, `:86`) `[eseguito]` | la #31 elimina tutto questo codice. La firma del webhook non è in questa riga: è in P2 e F1 |
| P16 | Codice mai usato: `HasUserPermissionSimple`, `UserProvider`, `ChannelProvider` (`permissions.go:114-121`, `:221`), `shared/constants`, l'invio di messaggi diretti (`message_handler.go:169`) e l'elenco ruoli (`roles.go:66`), senza route | nessun effetto; si elimina o si collega quando si tocca |
| P17 | Log e recovery registrati due volte (`router.go:25-30`) `[eseguito]`; ruolo utente riletto più volte per richiesta (`permissions.go:141`, `:177`, `:204`) | righe doppie nel log e poche query brevi |
| P18 | `backend/RBAC_SIMPLIFIED.md` e `docs/DB_MIGRATION.md` descrivono relazioni, colonne e regole che il codice non ha | si correggono nella #6; fino ad allora vale il codice |

## Verdetto per modulo

| Modulo | Verdetto | Motivo |
|--------|----------|--------|
| `users` | **correggere** | struttura valida e testata. Togliere Clerk (#31), aggiungere i permessi (#26), non estendere `Response` |
| `chat` | **rifare** | tutte le letture sono rotte e le regole d'accesso si contraddicono. Sono circa 320 righe senza test. Si salvano modello, DTO e route |
| `message` | **correggere** | l'invio funziona. Vanno sistemati l'elenco, l'ID del mittente e i messaggi diretti non collegati |
| `project` | **rifare** | esistono solo modelli, DTO e route: di fatto va scritto da zero |
| Permessi (`middleware`, `shared/models/permissions.go`) | **correggere** | ruoli e permessi per ruolo sono una buona base. Servono ID interno, regole corrette e un solo punto d'uso |
| Autenticazione (`shared/middleware/clerk_auth.go`, `shared/handlers/auth.go`) | **rifare** | lo fa già la #31. Nel frattempo serve la correzione urgente F1 |
| `shared/dto`, `shared/handlers/context_wrapper.go` | **tenere** | il formato d'errore è quello da usare ovunque. Il meccanismo `Response` resta confinato a `users` |
| `shared/router` | **correggere** | un solo elenco di route, con autenticazione sostituibile nei test |
| `shared/testing` | **tenere** | PostgreSQL vero e isolamento per transazione funzionano |
| `config` | **correggere** | l'avvio in produzione deve fallire se manca un valore |
| `database`, `common/models` | **correggere** | la migrazione oggi non fa nulla (`database/database.go:38-43`, #20). I tipi dei riferimenti vanno allineati |

## Issue di follow-up

Restano elencate qui. Nessuna viene aperta su GitHub, tranne F1: è la issue #16, riaperta. Sono in ordine consigliato.

| ID | Titolo | Cosa deve ottenere | Quando |
|----|--------|--------------------|--------|
| F1 | Respingere davvero le richieste con token non valido | Ogni verifica fallita risponde 401 e non esegue nulla. Il webhook rifiuta tutto se manca il segreto. Un test copre token senza chiave, scaduto e falso. Tracciata dalla issue #16 riaperta | subito (P2) |
| F2 | Correggere le regole di permesso di progetti, canali e ruoli | Modificare un progetto richiede il permesso di modifica. Fino alla #29 entra nei canali di progetto solo chi è admin o manager. L'assegnazione dei ruoli funziona o sparisce. Un test per ogni ruolo e operazione | prima di F3, o insieme (P3) |
| F3 | Usare l'ID interno dell'utente nei controlli di permesso | Il middleware traduce l'identità esterna in ID interno e una sola funzione la legge. `/auth/me` e le route protette funzionano per gli utenti sincronizzati | con F2 o subito dopo, prima di #31 (P1, P7) |
| F4 | Allineare tipi e vincoli del modello dati | Riferimenti `uuid`, chiavi esterne, unicità delle appartenenze, regola scritta per la cancellazione di utenti e progetti | prima di #20 o insieme (P5) |
| F5 | Far funzionare elenco canali e messaggi | Elenchi e dettaglio rispondono per ogni ruolo. `chat` e `message` hanno un service con test su PostgreSQL | dopo F4, prima di #29 (P4, P12) |
| F6 | Realizzare progetti e membri | Creazione, modifica, elenco filtrato e gestione dei membri. Chi crea un progetto ne diventa membro nella stessa transazione | dopo F2 e F4, prima di #29 (P6, P13) |
| F7 | Uniformare le risposte di errore | Un solo formato, nessun dettaglio del database al client, 400 o 404 per gli ID malformati | dopo (P8) |
| F8 | Rendere rigorosa la configurazione di produzione | L'avvio fallisce se manca un valore obbligatorio. Nessuna password nel sorgente. TLS, CORS e Swagger configurabili | prima di #23 e #25 (P9) |
| F9 | Provare le route con i permessi veri | Un solo elenco di route, autenticazione sostituibile nei test, comandi locali che includono tutti i moduli | meglio dentro #31 (P10) |

**Modifiche consigliate a issue esistenti**
- **#20**: le note di progetto confermano riferimenti `text` senza chiavi esterne. Con quello schema l'elenco canali fallisce, quindi F4 va prima o insieme.
- **#29**: aggiungere le dipendenze F2, F4, F5 e F6, e decidere canale privato, ruolo di progetto e accesso degli esterni.
- **#31**: togliere il riferimento agli hook di GORM e aggiungere il caso di due primi accessi contemporanei. Con F3 già fatta, la modifica di `chat` e `message` esce dall'ambito.
- **#26**: il difetto di P2 non richiede nemmeno un utente valido, quindi la protezione prevista da #26 non lo chiude. F1 va fatta subito, senza aspettare #26.

**Ordine complessivo:** F1, F2 con F3, F4 con #20, #31 con F9, #26, F5, F6, #29. F7 e F8 sono indipendenti, con F8 prima della produzione.

## Data Model

Questa analisi non cambia lo schema. La tabella riassume i modelli attuali e la correzione proposta in F4.

| Tabella | Riferimenti oggi (`text`, senza chiave esterna) | Correzione proposta |
|---------|--------------------------------------------------|---------------------|
| `users` | nessuno; unico indice aggiuntivo `clerk_id` | la #31 lo sostituisce con issuer e subject; l'unicità dell'email va decisa in #31 |
| `user_roles` | `user_id`, `resource_id` | eliminarla se F2 toglie l'assegnazione; altrimenti `uuid` e chiave esterna |
| `projects` | nessuno | nessuna |
| `project_members` | `user_id`, `project_id` | `uuid`, chiavi esterne, coppia unica |
| `channels` | `project_id` | `uuid`, chiave esterna, campo esplicito per canale privato (scelta in #29) |
| `channel_members` | `channel_id`, `user_id` | `uuid`, chiavi esterne, coppia unica |
| `messages` | `sender_id`, `channel_id`, `receiver_id` | `uuid`, chiavi esterne, esattamente uno fra canale e destinatario, indice su canale e data |
| `files` | `message_id`, `project_id` | `uuid`, chiavi esterne; nessun codice la usa oggi |

Farlo prima dei primi dati reali costa solo la modifica dei modelli. Dopo servono conversione delle colonne e pulizia delle righe orfane.
