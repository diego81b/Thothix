# Issue #22: ambiente Docker di sviluppo con riavvio automatico

Questo documento registra il run dell'issue #22 sul commit ae456c7 del branch dev, a partire dalla base ff1d178. Il run ha riusato l'analisi già registrata in `docs/kairos-summaries/feature_aggiornamento-versioni-docker-dev.md`.

## Obiettivo

L'issue chiedeva un ambiente Docker per lo sviluppo che riavvia l'API quando si salva un file Go. Le porte dell'ambiente di sviluppo devono essere pubblicate solo su 127.0.0.1. L'ambiente `staging` va tolto. CI e documenti devono seguire il nuovo assetto, e l'immagine di produzione deve contenere i certificati CA per le chiamate HTTPS al servizio di identità Clerk. Nessun file Go cambia: il riavvio lavora sul sorgente montato.

## Decisioni

Le decisioni che hanno cambiato il perimetro vengono per prime.

- Il requisito minimo di Docker diventa Docker Engine 28.0. Su Linux con un motore più vecchio, una porta pubblicata su 127.0.0.1 può restare raggiungibile dalla rete locale. Il README dichiarava 20.10.
- I certificati CA entrano nell'immagine di produzione già in questa issue, non alla issue 23. Senza di essi le chiamate HTTPS a Clerk falliscono, e anche i token validi verrebbero rifiutati (deduzione dell'analisi, poi verificata sull'immagine).
- Il compose base non pubblica più porte. Di conseguenza `npm run prod` non è raggiungibile dalla macchina di sviluppo fino alla issue 23, e il README lo dichiara.
- Il watcher è `air` con polling, installato solo nello stage `dev`: i salvataggi da Windows sono stati osservati ricaricarsi solo con il polling.
- Il test di configurazione legge le porte con `docker compose config --no-interpolate`, quindi non sostituisce né stampa valori del file `.env`.
- Il piano è in due wave perché i file sono 14, sopra il limite di 12: prima codice e prove, poi documenti.
- Il controllo automatico dei certificati CA in CI non è stato aggiunto: scelta della persona al gate, rimandata alla issue 23.

## Cosa è cambiato

- **Immagine** (`Dockerfile.backend`): quattro stage. `base` tiene certificati, strumenti e `go mod download`. `dev` installa air e monta il sorgente. `build` compila il binario come prima. `prod` resta l'ultimo stage e copia da `build` il binario e il bundle dei certificati CA.
- **Ambiente di sviluppo**: nuovo `docker-compose.dev.yml`, con il sorgente montato, due volumi con nome per le cache di moduli e di build, e le porte su 127.0.0.1. Nuovo `backend/.air.toml`. `docker-compose.yml` perde le porte.
- **Script**: `scripts/deploy.mjs` usa l'overlay nell'ambiente `dev` e non accetta più `staging`. `package.json` perde `staging` e `staging:down`, zx passa a 8.8.5 e il lockfile è rigenerato.
- **Test**: nuovo `scripts/compose.test.mjs`, con due test eseguiti da `node --test` senza dipendenze.
- **CI**: il job `docker-compose-test` mantiene il nome, usa entrambi i file `-f` in tutti i comandi, esegue il test di configurazione e attende fino a 300 secondi.
- **Documenti**: README, `docs/DOCKER_MODERNIZATION.md`, `docs/NODE_JS_GUIDE.md`, `.github/instructions/copilot.instructions.md` e una voce in `[Unreleased]` del CHANGELOG. Il file di esempio delle variabili conserva ancora il blocco dell'ambiente staging: vedi Aperto.

## Verifiche

- **Revisione del codice**: al primo passaggio READY, con sei punti `low`. Dopo due passate di correzione e il ricontrollo, READY con un punto `low` residuo, vedi Aperto.
- **Revisione di sicurezza**: un finding, categoria esposizione di rete, gravità bassa, chiuso alzando il requisito minimo di Docker Engine a 28.0. Il ricontrollo non trova finding.
- **Verifica dei test**: al primo passaggio NEEDS_FIXES per un gap formale, perché la verifica manuale di AC-16 non era registrata tra i vincoli. Registrata la verifica, il ricontrollo è READY.
- **Test automatici**: i 2 test del file nuovo passano, dopo essere stati visti fallire prima della modifica. La suite completa, 96 test, è passata nella passata P2 e non è stata rieseguita dopo le sole correzioni ai documenti e ai testi di aiuto.
- **Criteri di accettazione**:
  - AC-17 (porte solo su 127.0.0.1 nell'overlay, nessuna porta nel compose base): coperto dal test automatico. Verificato anche con lo stack avviato.
  - AC-20 (nessun comando `staging` in `package.json`): coperto dal test automatico.
  - AC-16 (riavvio dell'API al salvataggio di un file Go da Windows): verifica manuale, dichiarata dalla persona al gate. L'implementazione l'ha provata su Docker, con il salvataggio, il ricaricamento osservato nei log e la modifica annullata.
  - AC-32 (job `docker-compose-test` con i due file): confermato dalla CI su ae456c7, con esito positivo per `lint-and-security`, `test-backend`, `build-docker` e `docker-compose-test` con entrambi i file.
- **Immagine di produzione**: la prova HTTPS dal target `prod` passa con i certificati e fallisce senza, come previsto. Nessun controllo automatico la protegge, vedi Aperto.

## Rischi accettati

- Lo stack di produzione locale non è raggiungibile fino alla issue 23 (accettato al gate, scritto nel README).
- La prima compilazione avviene all'avvio del container con cache vuota. L'attesa in CI è portata a 300 secondi e lo start period dell'healthcheck a 120 secondi.
- Se una compilazione fallisce, air tiene in esecuzione il binario precedente. L'errore compare in `npm run dev:logs`, come scritto nel README.
- Chi ha un Docker Engine sotto la 28 deve aggiornarlo prima di usare `npm run dev`.

## Aperto

Ogni punto ha una persona che lo controlla.

- **Healthcheck di produzione (issue 23)**: `Dockerfile.backend` usa `pgrep`, che l'immagine base non contiene, e `docker-compose.prod.yml` sostituisce il controllo con `curl`, anch'esso assente. Il container di produzione risulta quindi sempre non sano. Difetto preesistente, non toccato da questa issue.
- **File di esempio delle variabili (issue 23)**: `.env.example` conserva il blocco commentato dell'ambiente staging, che `deploy.mjs` non accetta più.
- **Controllo dei certificati CA in CI (issue 23)**: nessun test o passo di CI fallisce se la copia dei certificati viene tolta dal Dockerfile. Scelta della persona al gate.
- **Guida Node, riga 239**: `LOG_LEVEL=debug npm run dev:logs` imposta una variabile che il progetto non legge. La riga è ancora presente nel file alla stesura di questo riassunto, accanto alla riga 238 già corretta. Da togliere.
- **Verifica manuale su Windows (AC-16)**: non è coperta da test automatici. La CI Linux non riproduce il mount da Windows, quindi una modifica futura al watcher potrebbe rompere il riavvio senza che la suite se ne accorga.

## Fasi non eseguite

Product manager e architetto sono stati saltati all'avvio su scelta della persona: l'analisi `feature_aggiornamento-versioni-docker-dev` resta il riferimento. Il QA (fase 5b) non è stato consegnato. La documentazione di funzionalità non è stata eseguita come fase separata: i documenti del repository sono stati aggiornati dall'implementazione.
