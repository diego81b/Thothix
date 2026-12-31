# Issue #20: creare le tabelle all'avvio dell'API

Questo documento registra il run dell'issue #20 sul branch dev, a partire dal commit d99053d. Le modifiche sono nel working tree e non ancora committate. Il run ha coperto tutte le aree: analisi, architettura, implementazione in tre passate, revisione del codice e di sicurezza in tre giri, test e documentazione.

## Obiettivo

Chi parte da un database vuoto deve trovare lo schema pronto, senza passi manuali. La issue chiedeva quattro cose: che l'API crei le otto tabelle dei modelli all'avvio (AC-10); che un riavvio su un database già migrato parta senza errori e conservi i dati (AC-11); che `npm run test:integration` esegua anche i test della migrazione (AC-12); che `npm run db:check` attenda le tre colonne comuni reali, `id`, `created_at` e `updated_at` (AC-13). La #34 è già nel ramo, quindi lo schema creato porta i vincoli di chiave esterna e di unicità.

## Decisioni

Prima le decisioni che hanno cambiato il perimetro.

- **Nessun dato da conservare.** La persona ha confermato che i database Thothix esistenti non hanno dati da tenere. La migrazione quindi non pulisce righe orfane né appartenenze doppie, e non converte i valori `text` in `uuid`. Su un database vecchio con dati non conformi l'API si ferma con un errore, e i documenti dicono di ricrearlo.
- **Sei rilievi bassi chiusi prima della chiusura.** La persona ha scelto di correggerli tutti nella passata finale, invece di accettarli come rischio.

Le scelte di progetto:

- `Migrate()` contiene l'unico elenco degli otto modelli e lo passa ad `AutoMigrate` dentro una transazione: o nascono tutte le tabelle, o nessuna. Il test dello schema chiama la stessa funzione usata in produzione e non ha un elenco proprio.
- `User` viene prima di `UserRole`: senza la tabella `users` la chiave esterna di `user_roles` non si crea.
- `npm run db:check` esce con errore anche su un database senza tabelle, perché un esito positivo su uno schema vuoto sarebbe falso.
- `db-verify.mjs` chiama `docker` senza shell, passa le query da stdin con `ON_ERROR_STOP`, legge utente e database dal container e accetta solo nomi fatti di lettere, cifre e underscore.
- I comandi SQL manuali dei documenti sono scritti per bash. Chi usa Windows passa da `npm run db:connect`.

## Cosa è cambiato

- **Migrazione** (`backend/internal/database/database.go`): `Migrate()` esegue `AutoMigrate` sugli otto modelli in una transazione. Nessun modello Go cambia e nessun endpoint cambia.
- **Test Go**: `backend/internal/database/database_integration_test.go` (nuovo) copre creazione, conservazione dei dati e rollback. `backend/internal/shared/testing/schema_integration_test.go` chiama `Migrate()` e perde il proprio elenco di modelli.
- **Script**: `scripts/dev.mjs` aggiunge `./internal/database` a `test:integration`. `scripts/db-verify.mjs` controlla le tre colonne, esce con errore su tabelle incomplete o schema vuoto, rifiuta argomenti non validi (anche `public.users`) e stampa il motivo quando `docker` non parte. `scripts/db-verify.test.mjs` (nuovo) lo prova con tre test.
- **CI** (`.github/workflows/ci.yml`): nel job `docker-compose-test` un passo esegue `scripts/db-verify.test.mjs` con `node --test`.
- **Documenti**: `README.md` (tolti `cmd/migrate` e `cmd/seed`, che non esistono; tre colonne; comandi SQL per utente e database del container; nota per bash e Windows), `docs/DB_MIGRATION.md` (creazione all'avvio, database creati prima di questa versione, verifiche), `CHANGELOG.md` (voce in `[Unreleased]`).
- **Git** (`.gitignore`): regola `/backup*.sql`, che copre i dump dei comandi di backup e restore del README.

Nessuna nuova variabile d'ambiente o segreto.

## Verifiche

- **Test Go**: 5 test nei due pacchetti toccati, tutti verdi. `Migrate` è coperta al 100% degli statement. `go vet` pulito. Il run completo di `npm run test:integration` è avvenuto nel primo passaggio.
- **Test Node**: 5 test in `scripts/db-verify.test.mjs` e `scripts/compose.test.mjs`, tutti verdi. I due test nuovi di `db-verify` sono stati visti fallire prima della correzione.
- **Prova di `db:check`** su un Postgres usa e getta: schema vuoto esce con 1, tabella con le tre colonne esce con 0, tabelle con colonne mancanti esce con 1 e le elenca. Un argomento che rompe la query esce con 3, con l'errore di PostgreSQL.
- **Stack di sviluppo**: con una migrazione che fallisce, il container resta attivo con zero riavvii. Dopo la correzione e `docker compose restart thothix-api`, l'API risponde e le tabelle sono otto.
- **`npm run db:connect`**: provato in un pseudo-terminale Windows su un compose temporaneo, con avvio, `\dt`, una query e uscita pulita.
- **Revisione del codice**: tre giri. Il primo READY con quattro punti bassi, tra cui il messaggio di errore quando `docker` non parte e la validazione degli argomenti. Il secondo READY con un punto sul passo CI. Il ricontrollo READY senza punti.
- **Revisione di sicurezza**: il primo giro SECURE con un finding basso: il comando di backup del README poteva lasciare un dump che git non ignorava. Chiuso con la regola in `.gitignore`, verificata con `git check-ignore`. Il giro finale e il ricontrollo non trovano finding.
- **Test verify**: al primo passaggio AC-13 risultava senza test automatico, con gravità media. Chiuso con `scripts/db-verify.test.mjs` e il passo CI. Il ricontrollo finale è READY.
- **Criteri di accettazione**:
  - AC-10 e AC-11: coperti dai test di integrazione Go.
  - AC-12: coperto dall'esecuzione di `npm run test:integration`, che include il pacchetto.
  - AC-13: coperto dal test di `check-basemodel`. La parte sui documenti non richiede test.
  - Nessun criterio richiede verifica manuale.

## Prima di avviare su un database esistente

- Un database creato da una versione precedente va ricreato con `docker compose down -v`, poi `npm run dev`. Il comando cancella tutti i dati del volume. La procedura è in `CHANGELOG.md` e in `docs/DB_MIGRATION.md`.
- L'`ALTER TABLE` a mano indicato nel riepilogo della #34 non serve più: la migrazione aggiunge anche `disabled_at`.

## Aperto

- **Esecuzione su GitHub Actions**: il passo nuovo di `ci.yml` non è ancora girato. Il job `docker-compose-test` non fissa la versione di Node, e `package.json` chiede la 22 o successiva. Chi fa il push controlla che il job `docker-compose-test` sia verde.
- **Linux**: la suite `db-verify.test.mjs` non è stata eseguita per intero su Linux.
- **Finestra interattiva**: `npm run db:connect` non è stato provato in una finestra reale, con frecce, Ctrl-C e ridimensionamento, né su Linux, né sullo stack del repository.
- **`backend/README.md`**: descrive ancora modelli superati (righe 340 e 586-594). È fuori perimetro, perché la issue non lo nomina.

## Rischi accettati

- Nello stack di sviluppo un errore di migrazione non riavvia il container: l'API resta ferma finché non si corregge il database e si esegue `docker compose restart thothix-api`. Scritto in `docs/DB_MIGRATION.md`.
- `AutoMigrate` aggiunge tabelle e colonne, ma non elimina né rinomina. Un cambio futuro di modello che toglie o rinomina una colonna va pianificato a mano: il progetto non ha migrazioni versionate, scelta dell'analisi.
- I comandi SQL manuali possono non funzionare in cmd.exe o in PowerShell. Sono scritti per bash nei documenti, con rimando a `npm run db:connect`.
- Ricreare un database vecchio ne cancella i dati. Accettato perché la persona ha confermato che non ce ne sono da conservare.

## Fasi non eseguite

- Product manager: non eseguito. Gli ID dei criteri sono quelli della issue.
- Release planner: non eseguito, perché non c'è un piano di deploy.
- QA (fase 5b): non consegnato.
- Documentazione: la bozza non ha trovato nulla da scrivere, perché i documenti sono stati aggiornati dall'implementazione. Le tre note basse della bozza sono state corrette nella passata finale.
