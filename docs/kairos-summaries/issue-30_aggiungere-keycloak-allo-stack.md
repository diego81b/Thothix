# Issue #30: aggiungere Keycloak allo stack

Questo documento registra il run dell'issue #30 sul branch dev, a partire dal commit af919f2. Il run ha coperto tutte le aree previste: analisi, architettura, implementazione, revisione, sicurezza, test e documentazione. Le modifiche sono nel working tree e non sono committate.

## Obiettivo

L'issue chiedeva un Keycloak proprio, installabile dove gira Docker, con il realm `thothix` già pronto, utenti di prova in sviluppo e un compose di produzione separato. Keycloak ora parte con `npm run dev` su `127.0.0.1:8081`, e `docker-compose.keycloak.yml` lo installa in produzione in modo facoltativo. L'API non cambia: continua ad accettare i token di Clerk. Il passaggio a OIDC è della #31, Active Directory della #32, il deploy su Coolify della #24. Il contratto del token (client, audience `thothix-api`, claim `roles`, ruoli `thothix-*`, access token di 5 minuti) è fissato per le due issue successive.

## Decisioni

Prima quelle che hanno cambiato il perimetro:

- Un comando documentato crea il database `keycloak` su un volume Postgres di sviluppo già esistente. L'issue non lo nomina, ma Postgres esegue gli script di inizializzazione solo su volume vuoto: senza il comando, Keycloak resta in riavvio.
- La regola sulle password (almeno 12 caratteri, diverse dal nome utente) non sta nel realm. Con la regola attiva Keycloak 26.8.4 rifiuta l'import degli utenti di prova e non parte. In produzione la regola è un passo manuale di `docs/KEYCLOAK.md`; in sviluppo non c'è.
- Lo script SQL sta in `keycloak/dev/`, fuori da `db-init/`, perché il Dockerfile di Postgres copia tutta quella cartella anche nell'immagine di produzione.
- Il realm non contiene utenti né segreti. Gli utenti di prova stanno in `keycloak/dev/`, che la produzione non monta.
- Gli indirizzi di ritorno di `thothix-web` nel file sono solo locali (`http://localhost:30001`). L'indirizzo di produzione arriva da `THOTHIX_WEB_URL`, obbligatoria in produzione.
- In produzione Keycloak usa un Postgres esterno con database dedicato, sulla rete `coolify`, come già previsto per #23 e #24. L'immagine è quella ufficiale 26.8.4, con i file montati uno per uno.
- Il test di integrazione ottiene il token dalla pagina di login di `thothix-web` con PKCE, così prova il client vero.

## Cosa è cambiato

- **Realm e utenti**: `keycloak/thothix-realm.json` (realm `thothix`, client `thothix-api` e `thothix-web`, mapper di audience e di ruoli, quattro ruoli `thothix-*`, access token di 300 secondi, protezione dai tentativi attiva); `keycloak/dev/thothix-users-0.json` (quattro utenti di prova, uno per ruolo); `keycloak/dev/create-database.sql` (crea il database `keycloak`).
- **Compose e configurazione**: `docker-compose.dev.yml` (servizio `keycloak` su `127.0.0.1:8081`, script SQL montato solo qui); `docker-compose.keycloak.yml` (nuovo, senza porte pubblicate, con nome di progetto proprio, rete `coolify` e otto variabili obbligatorie: l'avvio si ferma e ne indica il nome se una manca o è vuota); `.env.example` (blocco commentato con i soli nomi delle variabili di produzione).
- **Test e CI**: `scripts/keycloak.test.mjs` (nuovo), che passa a Compose un file di variabili temporaneo così il `.env` locale non viene letto; `scripts/compose.test.mjs`; `backend/internal/shared/testing/keycloak_integration_test.go` (nuovo), con token per ruolo, rifiuto di `offline_access`, refresh token monouso e persistenza; `.github/workflows/ci.yml`, con il test Node e la richiesta a `/realms/thothix` dopo l'avvio dello stack.
- **Documentazione**: `docs/KEYCLOAK.md` (nuovo), con sviluppo, contratto del token, primo avvio in produzione e cambio del realm; `README.md`, `docs/CI_CD_GITHUB_ACTIONS.md`, `docs/DOCKER_MODERNIZATION.md`; `CHANGELOG.md`, voce in Unreleased.

## Verifiche

La prima revisione ha trovato difetti che sono stati corretti in tre passate (P3, P4 e P5). Le verifiche finali sono i ricontrolli sui file correnti.

- **Revisione del codice**: la prima passata dava READY con quattro punti. Due medi sono stati corretti (ruoli predefiniti per la console account e forma di `aud`); uno è rimasto da verificare in CI, uno è un difetto preesistente nel README. Ricontrollo dopo P5: READY, nessun punto aperto.
- **Revisione di sicurezza**: la prima passata dava SECURE con cinque rilievi, due medi e tre bassi, tutti sulla configurazione dell'autenticazione e del realm, più la versione dell'immagine. Due sono chiusi nel realm (ambito dei ruoli nel token, rotazione dei refresh token), uno nei passi di primo avvio in produzione (protezione dai tentativi sul realm amministrativo), uno con un passo manuale di produzione (politica delle password). L'ultimo è accettato dopo il controllo degli avvisi pubblicati per la versione 26.8.4, senza riscontri. Ricontrollo dopo P5: SECURE, nessun rilievo.
- **Test**: la prima passata dava READY con 39 test passati e due lacune medie sul cablaggio dei compose (comando, variabili di produzione, mount e hostname dello sviluppo), chiuse con test in `scripts/keycloak.test.mjs`. Ricontrollo: READY, 22 test Node e 7 casi Go passati.
- **Criteri di accettazione**: AC-2 è coperto da `token_per_ruolo`, AC-3 dai sedici casi di variabili mancanti o vuote, AC-4 da `persistenza`. Per AC-1 un progetto Compose temporaneo con solo Postgres e Keycloak è risultato `healthy`, e il realm risponde 200 sull'indirizzo di sviluppo. Il passo di CI e lo stack con l'API non sono stati eseguiti.
- **Documentazione**: ricontrollata sui file correnti dopo P4 e P5. Due gap di gravità bassa accettati: la tabella dei servizi del README indica porte che non corrispondono a nessun servizio (errore preesistente, non toccato), e la frase sul riuso dei refresh token è provata a mano su 26.8.4 ma non da un test automatico.

## Aperto

- **Q4, CI e stack completo.** Il run non ha fatto push, quindi i nuovi passi di CI e lo stack con l'API non sono mai stati eseguiti. Si sapranno dopo il push, dal job `docker-compose-test`, prima del merge. Anche il test Go sul runner Linux resta da provare.
- **Q5, avvio di produzione.** Keycloak non è mai stato avviato dietro Traefik e Coolify. Serve l'ambiente della #24, che deve anche verificare che il file del realm sia presente sul server: su Docker Desktop, con il file assente, il container parte senza realm e nessuno lo nota. Il controllo di `/realms/thothix` va nei passi del primo avvio.
- Nessun vincolo resta aperto: C1-C24 sono risolti.

## Prima di avviare su un ambiente esistente

- Chi ha già un volume Postgres di sviluppo deve, una volta e con lo stack acceso, creare il database: `docker exec thothix-postgres-dev sh -c 'createdb -U $POSTGRES_USER keycloak'`. Keycloak riparte da solo. Lo sviluppo non richiede variabili nuove: i `.env` esistenti continuano a funzionare.
- Chi ha già importato il realm in sviluppo deve eliminarlo dalla console e riavviare Keycloak, perché l'import non aggiorna un realm esistente.
- In produzione le otto variabili vanno impostate sul server, in `.env.prod` o nelle variabili di Coolify. Dopo il primo avvio si seguono i passi di `docs/KEYCLOAK.md`.

## Rischi accettati

- Il file del realm non si applica a un'installazione già avviata: le modifiche future seguono la procedura di `docs/KEYCLOAK.md`.
- `THOTHIX_WEB_URL` conta solo al primo avvio. Un valore sbagliato si corregge dalla console.
- In sviluppo Keycloak usa l'utente amministratore di Postgres e quindi raggiunge anche i dati dell'API. In produzione il database è dedicato.
- Sulla rete `coolify` altri container possono raggiungere Keycloak senza passare da Traefik. Nessuna porta è pubblicata e la documentazione chiede di tenere su quella rete solo container fidati.
- In produzione la console di amministrazione è raggiungibile allo stesso indirizzo del login. È mitigata con un amministratore personale e secondo fattore, e con il limite a `/admin` sul proxy da applicare con la #24.
- Fino alla #31 l'API non accetta i token di Keycloak: il beneficio arriva con quella issue.

## Fasi non eseguite

Release planner non eseguito: non c'è un piano di deploy, perché il rilascio in produzione è della #24. QA (fase 5b) non consegnato. Documentazione eseguita, con i file elencati in "Cosa è cambiato".
