# Issue #19: aggiornamento di Go e Postgres e riparazione della CI

Questo documento registra il run dell'issue #19, chiuso il 2026-12-27. Il run copriva tutte le aree e parte dall'analisi `docs/kairos-summaries/feature_aggiornamento-versioni-docker-dev.md`. Alla chiusura le modifiche sono nel working tree e non sono committate. Restano da fare il push su `dev` e il controllo della CI su GitHub.

## Obiettivo

L'issue allinea in tutto il progetto la versione di Go (1.27.5), quella di Postgres (17.12) e quella di golangci-lint (2.16.0), e ripara la CI, così che ogni push su `dev` esegua tutti i job con successo. Dipende dall'issue #18, già chiusa. I criteri di accettazione sono sette (da AC-3 a AC-9). Nessun endpoint, nessuna tabella e nessun contratto cambia.

## Decisioni

Le decisioni che hanno cambiato il perimetro vengono per prime.

- La CI stampa nel log del job le segnalazioni di gosec, oltre a scrivere `results.sarif`. Il report restava sul server di build e un job verde non lo mostrava. La persona ha scelto la stampa nel log.
- Il difetto del controllo di salute dell'immagine di produzione dell'API resta fuori da questa issue. Va tracciato a parte (vedi Aperto).
- AC-3, cioè la versione 17.12 dell'immagine di sviluppo, si verifica con una prova su Docker e non con un test nuovo.
- Docker è stato acceso durante il run e le prove che richiedono container sono state eseguite, anziché rinviate al push.
- Ogni versione ha una sola fonte: `backend/go.mod` per Go, `backend/.golangci-lint-version` per il linter. swag e gosec si installano a versione esatta con `go install`, senza aggiungerli a `go.mod`.
- Il test sulle estensioni usa l'immagine ufficiale 17.12 con utente e database diversi da `postgres`, perché con l'utente `postgres` il difetto non emerge.
- `golangci-lint-action` resta alla `v10.0.0`, anche se il tag mobile `v10` ora esiste.
- In `backend/README.md` il comando di installazione di swag usava `@latest`. Ora usa `v1.16.3`, la versione di `go.mod`.
- Le righe citate dalla issue erano spostate dopo #18. Il design le ha riallineate prima della scrittura.
- La persona ha scelto di non applicare l'etichetta `size:L` alla issue su GitHub.
- Il piano di prova manuale è nel repository: `docs/qa-plans/issue-19_aggiornare-go-postgres-riparare-ci.md`.

## Cosa è cambiato

- **Go:** `backend/go.mod` dichiara `go 1.27.5` senza la riga `toolchain`. `Dockerfile.backend` usa `golang:1.27.5-alpine`. I workflow leggono la versione da `go.mod`.
- **Postgres:** `Dockerfile.postgres` parte da `postgres:17.12-alpine` e non installa più `postgresql-contrib`, perché l'immagine ufficiale contiene già le tre estensioni. I tag `17.12-thothix1.0-dev` e `17.12-thothix1.0-prod` sono in `docker-compose.yml` e `docker-compose.prod.yml`.
- **Inizializzazione del database:** `db-init/01-init-thothix.sh` legge `POSTGRES_USER` e `POSTGRES_DB`, che il container riceve. Prima leggeva `DB_USER` e `DB_NAME`, che il container non riceve. Lo script crea `uuid-ossp`, `pg_trgm` e `unaccent` nel database configurato. Vale solo per un volume vuoto.
- **Test:** `backend/internal/shared/testing/db_init_integration_test.go` (nuovo) contiene `TestInitScriptsIntegrationCreateExtensions`, che avvia un database vuoto con gli script e verifica le tre estensioni. `testcontainers.go` usa l'immagine 17.12 e accetta gli script di avvio. `scripts/dev.mjs` include la cartella del test tra i percorsi di integrazione.
- **Linter:** `backend/.golangci.yml` è convertito al formato v2 con `golangci-lint migrate`, senza le esclusioni inutili. `backend/.golangci-lint-version` (nuovo) contiene `v2.16.0`. Prima di `npm run lint` e dei pre-commit, `scripts/dev.mjs` confronta la versione installata: se è diversa o manca, il comando esce con errore e mostra il comando di installazione.
- **CI (`ci.yml`):** i nomi dei quattro job restano invariati, perché diventeranno controlli obbligatori su `main`. Le Actions sono alle versioni indicate nella issue. Le immagini si costruiscono dal contesto `.` con `Dockerfile.backend`, prima puntato a una cartella senza Dockerfile. gosec usa il percorso corretto (`github.com/securego/gosec/v2/cmd/gosec@v2.31.0`), non ha più `continue-on-error` e stampa le segnalazioni nel log. Il job sullo stack avvia `docker compose up -d --build --wait` e controlla `/health`, con log in caso di errore.
- **Altri workflow:** `basic-checks.yml` installa golangci-lint prima di `npm run lint`. `basic-checks.yml` e `debug.yml` usano le Actions nuove, Go da `go.mod` e swag fissato alla versione di `go.mod`.
- **Documentazione:** README, `backend/README.md`, `docs/CI_CD_GITHUB_ACTIONS.md`, `docs/DOCKER_MODERNIZATION.md`, `docs/NODE_JS_GUIDE.md`, `.github/instructions/copilot.instructions.md`. In `CHANGELOG.md` c'è una voce sotto `Unreleased`. Avvisa chi ha già l'ambiente locale che `go install` sostituisce il binario di golangci-lint, usato anche da altri progetti sulla stessa macchina. Avvisa anche che i volumi esistenti restano invariati e non ricevono le estensioni.

## Verifiche

- **Impatto:** dimensione L, rischio medio. Un rischio alto: la CI completa non si vede prima del push su `dev`. Quattro rischi medi e due bassi, ciascuno con una mitigazione concreta.
- **Revisione del codice:** il primo giro dava READY con quattro segnalazioni. Due medie restavano aperte: la prova con Docker e la CI su GitHub. Due basse sono state corrette o accettate. Il ricontrollo dopo la correzione di gosec dà READY.
- **Sicurezza:** verdetto SECURE. Due finding, entrambi chiusi o risposti. Categoria dipendenze, medio: il run ha verificato che la 17.12 è l'ultima 17.x disponibile e non esistono correzioni successive. Categoria injection, basso: il report dello scanner non era visibile a nessuno. Ora è nel log del job. Il ricontrollo dà SECURE.
- **Test:** il primo giro era NEEDS_FIXES per l'ambiente, non per il codice. Con Docker spento, cinque test con container non partivano (64 passati, 5 falliti). Con Docker acceso la suite completa dà 84 passati e 0 saltati. Il test sulle estensioni è rosso con lo script precedente (`role "postgres" does not exist`) e verde con il nuovo.
- **Immagini e stack:** le due immagini si costruiscono. `postgres --version` nell'immagine dà 17.12. Lo script, con un utente diverso da `postgres`, crea le tre estensioni. Lo stack con `--wait` risulta healthy e `/health` risponde 200. gosec scrive un `results.sarif` non vuoto.
- **Lint:** con golangci-lint 2.16.0, `npm run lint` dà 0 segnalazioni. Con la 1.64.8 installata sul PC, il comando si ferma con il messaggio atteso. Il ramo «linter assente» non è stato eseguito a mano.
- **Prova locale:** progetto Compose temporaneo `thothix-prova`, con override in una cartella temporanea e un file di ambiente con valori fittizi. Container, volumi, reti e immagini di prova sono stati rimossi.
- **Criteri di accettazione:** AC-3 e AC-5 si provano con Docker. AC-4 con il test automatico. AC-6 con la suite completa. AC-7 a mano con le due versioni del linter. AC-9 leggendo le righe `uses:`, senza test. AC-8 resta aperto.

## Aperto

- **CI su GitHub (AC-8).** Il push su `dev` tocca alla persona. Dopo il push, `ci.yml` e `basic-checks.yml` devono risultare verdi. Questi workflow non hanno mai girato su GitHub con questo codice. Se il passo dello stack fallisce, va riletta la frase del CHANGELOG sul controllo di `/health`, che è un gap basso.
- **Immagine di produzione dell'API.** Il controllo di salute dello stage `prod` chiama `pgrep`, che l'immagine `ubi-micro` non contiene. Il container risulterebbe sempre non sano. Oggi nessuno è colpito, perché sviluppo e CI usano lo stage `dev`. Va tracciato come issue a parte. Il testo è in `.kairos/issue-19_aggiornare-go-postgres-riparare-ci/_findings.md`. Il controllo dovrebbe usare un comando presente nell'immagine, per esempio un sotto-comando del binario che interroga `/health`.
- **Linter sul PC.** È installata la 1.64.8. Finché non si esegue `go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0`, `npm run lint` e i pre-commit si fermano. Il comando sostituisce il binario condiviso con altri progetti.
- **Prova manuale.** I casi MT1 (messaggio di `npm run lint` con versione errata o assente) e MT2 (CI su `dev` dopo il push) spettano al tester e alla persona. Le regressioni RT1, RT2 e RT3 (`npm run dev`, pre-commit, `test:integration`) non risultano eseguite in questo run.
- **Commit.** Le modifiche non sono committate. Sono 21 file modificati o nuovi, più il piano di prova.

## Rischi accettati

- **R1, alto (CI non vista prima del push):** mitigato con le prove locali di ogni comando dei job. AC-8 resta aperto fino al push.
- **R9, medio (linter sul PC):** accettato. Il 2.16.0 è stato usato da una cartella temporanea in testa al `PATH`, senza toccare la 1.64.8. Il comando di installazione va eseguito dalla persona.
- **R2-R8, R10 e R11:** ciascuno ha la mitigazione prevista nei documenti del run. R8 (Docker spento) è chiuso da questo run.

## Fasi non eseguite

Il run copriva tutte le aree. Non è stata eseguita la pianificazione del rilascio, che non compare tra gli agenti attivi. La documentazione è stata eseguita: il CHANGELOG e `backend/README.md` sono aggiornati nei file.
