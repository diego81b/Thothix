# Issue #34: allineare tipi e vincoli del modello dati

Questo documento registra il run dell'issue #34 sul branch dev, a partire dal commit 27730f6. Il run ha coperto tutte le aree previste: analisi, architettura, implementazione, revisione, sicurezza, test e documentazione.

## Obiettivo

L'issue chiedeva tre cose: che tutti i riferimenti tra tabelle siano `uuid` con chiave esterna, che la stessa appartenenza a un progetto o a un canale non possa essere inserita due volte, e che la regola per la cancellazione di utenti e progetti sia scritta e provata. Il modello aveva riferimenti `text`, nessuna chiave esterna e nessuna unicità, quindi il database accettava righe orfane e appartenenze doppie. La migrazione all'avvio (#20) avrebbe creato le tabelle con questi difetti: questa issue va fatta prima o insieme alla #20.

## Decisioni

Prima le decisioni che hanno cambiato il perimetro:

- La disabilitazione degli utenti si realizza in questa issue, non solo la regola scritta. `DELETE /api/v1/users/:id` e il webhook Clerk `user.deleted` disabilitano l'utente e conservano la riga, con i suoi messaggi, file e appartenenze.
- La correzione della verifica della firma del webhook Clerk resta alla #31. Fino ad allora la disabilitazione via webhook non opera con le consegne reali, e i documenti dicono di disabilitare anche via API.
- Il controllo di ruolo sulle route utenti, la riattivazione e il blocco degli utenti sconosciuti restano alla #26.
- La disattivazione di un progetto via API resta alla gestione progetti (#37). Oggi `DELETE /api/v1/projects/:id` risponde 204 senza fare nulla. Il database rifiuta la cancellazione di un progetto con dati collegati.
- `GET /api/v1/users/:id` risponde 404 a un ID che non è un UUID, come già facevano modifica e disabilitazione.

Le scelte di progetto:

- I vincoli sono relazioni GORM con `ON DELETE RESTRICT`, escluse dal JSON. L'alternativa, SQL separato eseguito dopo `AutoMigrate`, avrebbe descritto lo schema in due posti.
- Lo stato dell'utente è la colonna `disabled_at`, non `gorm.DeletedAt`, perché quest'ultimo nasconderebbe l'utente dagli elenchi e dalle risposte dei messaggi che ha scritto. Un utente disabilitato resta leggibile in elenco e dettaglio.
- `user_roles` resta. Il suo `user_id` diventa `uuid` con chiave esterna. `resource_id` diventa `uuid` ma senza chiave, perché indica un progetto oppure un canale. La sorte della tabella è alla #35.
- Un utente disabilitato riceve 403 su ogni route protetta, e 500 se il suo stato non si può leggere. Un utente non ancora presente nel database passa, altrimenti il primo accesso fallirebbe.
- Il rifiuto della creazione di un utente con l'email di uno disabilitato ignora maiuscole e minuscole e non si applica a un'email vuota.
- `channels.project_id` resta nullabile.

## Cosa è cambiato

- **Modelli e schema** (`backend/internal/users/domain/user.go`, `backend/internal/project/domain/project.go`, `backend/internal/chat/domain/channel.go`, `backend/internal/message/domain/message.go`, `backend/internal/shared/models/permissions.go`): tipi `uuid`, chiavi esterne e coppie uniche per `project_members` e `channel_members`. Nessuna migrazione parte all'avvio: lo schema cambia solo nei modelli.
- **Disabilitazione e accesso** (`backend/internal/users/service/user_service.go`, `backend/internal/shared/middleware/reject_disabled_user.go` nuovo, `backend/internal/shared/router/router.go`, `backend/internal/shared/handlers/auth.go`, `backend/internal/shared/constants/errors.go`): il middleware è montato dopo l'autenticazione Clerk, e il webhook ne resta fuori. Le scritture dell'utente escludono `disabled_at`, così una modifica o una sincronizzazione contemporanea alla disabilitazione non la annulla.
- **Risposte e Swagger** (`backend/internal/users/handlers/user_handler.go`, `backend/docs/docs.go`, `backend/docs/swagger.json`, `backend/docs/swagger.yaml`): `DELETE /users/{id}` descritto come disabilitazione, messaggio di risposta `User disabled successfully`, documentazione rigenerata.
- **Documenti**: `docs/DB_MIGRATION.md` (regola per utenti e progetti, ordine dei modelli, dati personali conservati, procedura per i database esistenti), `docs/CLERK_INTEGRATION.md`, `backend/RBAC_SIMPLIFIED.md`, `CHANGELOG.md` (voci in Unreleased).
- **Test**: `backend/internal/shared/testing/schema_integration_test.go` e `relations_json_integration_test.go` (nuovi), `backend/internal/shared/middleware/reject_disabled_user_test.go` (nuovo), `backend/internal/shared/middleware/clerk_auth_test.go`, `backend/internal/users/service/user_service_test.go`, `backend/internal/users/e2e/user_end_to_end_test.go`.

Nessuna nuova variabile d'ambiente o segreto.

## Verifiche

- **Schema**: i test girano su PostgreSQL in container. Verificano le colonne `uuid`, undici chiavi esterne `RESTRICT`, l'assenza di chiave su `resource_id`, il rifiuto di doppioni in progetti e canali, e il rifiuto della cancellazione di un progetto con membri. Prima dell'implementazione il modello è stato provato in un modulo temporaneo con le versioni di GORM e PostgreSQL del progetto. La prova ha fatto emergere due problemi, corretti: i salvataggi dell'utente riscrivevano `disabled_at`, e `AutoMigrate` crea la chiave di `user_roles` solo se riceve `User` per primo.
- **Revisione del codice**: READY al primo passaggio, con sei punti. Dopo le correzioni e due ricontrolli, READY senza punti aperti.
- **Revisione di sicurezza**: al primo passaggio due finding di gravità media, uno sulla verifica della firma del webhook e uno sul controllo di ruolo sulle route utenti. Entrambi sono documentati e rimandati alle issue #31 e #26. Nei ricontrolli il verdetto è SECURE. Resta un punto di gravità bassa: il testo d'errore del database compare in alcune risposte 500.
- **Test**: la suite del backend passa con 134 test, 0 falliti, 0 saltati. Il percorso `GET /api/v1/auth/me` è stato visto fallire prima della correzione (404 invece di 200), poi è passato.
- **Criteri di accettazione**:
  - AC-1, riferimenti `uuid` con chiave esterna: coperto dal test di schema. Unica eccezione prevista: `user_roles.resource_id`.
  - AC-2, appartenenza unica: coperto sul database per progetti e canali. L'iscrizione via API è ancora un segnaposto, quindi la prova è solo sul database.
  - AC-3, regola scritta e provata: coperta dai test di disabilitazione via API e dopo la cancellazione su Clerk, e dal rifiuto della cancellazione di un progetto con dati collegati. La parte scritta è in `docs/DB_MIGRATION.md`.
  - Nessun criterio richiede una verifica manuale.

## Prima di avviare su un database esistente

- Un database già creato va aggiornato a mano prima di avviare questa versione, con `ALTER TABLE users ADD COLUMN disabled_at timestamptz;`. Senza la colonna ogni route protetta risponde 500. La procedura è in `CHANGELOG.md` e in `docs/DB_MIGRATION.md`.
- Tipi, chiavi esterne e coppie uniche arrivano sul database solo con la #20. Fino ad allora sono provati solo sui database di test.

## Rischi accettati

- Fino alla #26, qualunque utente autenticato può disabilitare un altro utente, admin compresi, e nessuna route riattiva un utente. Il rifiuto della nuova registrazione con l'email di un disabilitato vale solo per la sincronizzazione: le altre route non controllano ancora i permessi, e la modifica dell'email di un utente disabilitato non è limitata. Documentato in `docs/DB_MIGRATION.md`.
- Fino alla #31, il webhook Clerk rifiuta le consegne reali. Chi viene eliminato su Clerk va disabilitato a mano con `DELETE /api/v1/users/:id`, usando l'ID interno (un UUID), che si trova in `GET /api/v1/users` cercando per `clerk_id`. Documentato in `docs/CLERK_INTEGRATION.md` e `docs/DB_MIGRATION.md`.
- Fino alla gestione progetti (#37), la disattivazione di un progetto via API non esiste. Documentato in `docs/DB_MIGRATION.md`.
- Dopo la cancellazione su Clerk restano nel database email, nome e ID Clerk. La conservazione è voluta, ma una richiesta di eliminazione va gestita a mano. Documentato in `docs/DB_MIGRATION.md`.
- Difetti preesistenti, non corretti in questa issue:
  - `POST /api/v1/auth/sync` salva il nome vuoto e sovrascrive quello esistente.
  - `POST /api/v1/auth/sync` risponde con errore interno se il profilo Clerk non ha email principale o immagine, quindi un utente con profilo incompleto non riesce a entrare. È il difetto con l'impatto più alto, e non è di sicurezza.
  - I webhook `user.created` e `user.updated` ricevono l'evento ma non scrivono nel database. I documenti lo dicono.
  - Alcune risposte 500 mostrano il testo dell'errore del database. Gravità bassa. È corretto solo il caso di un ID che non è un UUID.
  - Swagger non elenca il 403 sulle altre route protette. Gravità bassa.

## Aperto

- **Dati esistenti (#20)**: va deciso come trattare righe orfane, appartenenze doppie e valori `text` che non sono UUID nei database esistenti. La pulizia e la conversione spettano alla #20, che le deve completare prima di applicare i vincoli.
- **Elenco utenti (#26)**: la risposta non mostra lo stato di disabilitazione.
- **Chat e messaggi**: gli handler passano ancora l'ID Clerk dove serve l'ID interno. È un rilievo della revisione, fuori dal perimetro di questa issue.
- **Fuori perimetro, già assegnati**: sorte di `user_roles` (#35), canali privati (#29).

## Fasi non eseguite

- Release planner: non eseguito, perché non c'è un piano di deploy.
- QA (fase 5b): non consegnato.
- Documentazione: la bozza ha segnalato tre punti. I due di gravità media (permessi sugli utenti disabilitati e webhook che non salvano) sono stati corretti nei documenti durante le passate di chiusura. Il punto sul 403 in Swagger resta aperto, come detto sopra. I documenti sono stati scritti dall'implementazione.
