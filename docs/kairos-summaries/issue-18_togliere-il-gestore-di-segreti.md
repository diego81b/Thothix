# Issue #18: rimozione del gestore di segreti e di ngrok

Questo documento registra il run dell'issue #18, chiuso il 2026-12-24. Il run è partito dall'analisi già registrata in `docs/kairos-summaries/feature_aggiornamento-versioni-docker-dev.md`, che aveva già deciso la rimozione del gestore di segreti. Alla chiusura del run le modifiche sono nel working tree e non ancora committate.

## Obiettivo

L'issue toglie dal progetto il gestore di segreti e il tunnel ngrok. Il codice Go non usava il gestore, e il suo client non aveva chiamanti. Il tunnel serviva ai test locali dei webhook di Clerk. Insieme vanno via le variabili `JWT_SECRET` ed `ENCRYPTION_KEY`, che comparivano solo nel client rimosso, e `backend/go.sum` viene versionato. Tre criteri di accettazione controllano il risultato: AC-2 (build del codice Go e delle immagini Docker), AC-15 (`npm run dev` e `/health` che risponde 200) e AC-31 (nei file versionati il nome del gestore compare solo nel CHANGELOG).

## Decisioni

Le decisioni che hanno cambiato il perimetro vengono per prime.

- Il pacchetto del client viene cancellato prima di `go mod tidy`. Nell'ordine inverso la libreria del gestore resterebbe in `go.mod` e nel `go.sum` versionato, contro AC-31.
- Il comando per pulire i volumi locali del gestore va nel CHANGELOG e non nel README, perché il README non può nominare il gestore.
- Il run ha aggiunto `--remove-orphans` ai comandi di avvio e arresto. Senza il flag, il container del gestore rimasto su una macchina che aveva già avviato l'ambiente non verrebbe rimosso. Il flag rimuove i container orfani del progetto Compose e lascia i volumi.
- Il CHANGELOG descrive la rimozione dei container orfani, con la nota che i volumi restano.

## Cosa è cambiato

- **Codice Go:** via il pacchetto client del gestore e le sue dipendenze in `backend/go.mod`. `backend/go.sum` è versionato.
- **Compose:** `docker-compose.yml` e `docker-compose.prod.yml` non hanno più il servizio del gestore, i suoi volumi, le sue variabili e le dipendenze che lo citavano, né `JWT_SECRET` ed `ENCRYPTION_KEY`.
- **Script e comandi:** `scripts/deploy.mjs` non ha più il comando del gestore. `npm run dev` avvia solo i container. Sono stati cancellati due script di supporto, il Dockerfile dedicato e il file di configurazione del gestore. Via anche i comandi npm del gestore e di ngrok.
- **CI:** `.github/workflows/basic-checks.yml` non ha più il controllo di connettività al gestore né le sue variabili. Il passo dei test esegue solo `go test`.
- **Git:** tolte da `.gitignore` le regole del gestore, dopo aver verificato che nessun file le avrebbe coperte. `backend/go.sum` non è più ignorato.
- **Documentazione:** ripulita. Cancellata la guida dedicata all'integrazione. README, README del backend, le guide CI/CD e Docker e le istruzioni per Copilot non citano più il gestore né ngrok. Nel riassunto dell'analisi precedente sono riscritte le due righe che citavano il nome.
- **CHANGELOG.md:** nuova voce in `Unreleased` con la rimozione e la pulizia dei container.

## Verifiche

- **Impatto:** dimensione L, rischio medio. Quattro rischi medi accettati, ciascuno con una mitigazione concreta. Nessun test nuovo: l'issue esclude codice nuovo e i tre criteri si provano con comandi.
- **Build (AC-2):** `go build` e le build Docker dei target dev e prod, eseguite su una copia esportata dell'albero, sono riuscite. La CI esegue `go mod tidy` prima di compilare, quindi da sola non prova che `go.sum` sia completo.
- **Avvio (AC-15):** `npm run dev` ha chiuso con esito 0 e `/health` ha risposto 200, con un file di ambiente con valori fittizi. Questa prova è precedente al flag `--remove-orphans`, che è stato verificato solo nel comando generato.
- **Riferimenti (AC-31):** nei file verificati il nome del gestore compare solo nel CHANGELOG.
- **Revisione del codice:** verdetto READY dopo una correzione e il ricontrollo.
- **Sicurezza:** verdetto SECURE, nessun difetto critico o alto.
- **Test:** suite Go completa con 83 test passati, 0 falliti, 0 saltati. `go mod tidy` non produce differenze. Il workflow CI modificato non è mai stato eseguito su GitHub.

## Aperto

Questi punti restano da chiudere, ciascuno con la persona che lo controlla.

- **Container rimasti (bloccante).** Non è ancora verificato che, sulle macchine che avevano già avviato l'ambiente, il container del gestore sparisca al primo `npm run dev`. Dopo il primo avvio, `docker ps -a` deve mostrare solo i container di Thothix.
- **File di esempio delle variabili.** Va riletto prima del commit, per verificare che restino tutte le variabili ancora usate e che non sia rimasto alcun riferimento al gestore.
- **Macchina di sviluppo.** Le variabili `JWT_SECRET` ed `ENCRYPTION_KEY` e le righe del gestore non servono più: chi le ha nel proprio ambiente locale può toglierle. Il file eseguibile di ngrok, non versionato, può essere eliminato dalla radice.
- **Prima esecuzione CI.** Il workflow modificato va verificato al primo push.
- **Altri punti emersi nel run.** Sono tracciati in issue separate.

## Fasi non eseguite

Il run copriva tutte le aree. Non sono state eseguite le fasi di QA, di documentazione di funzionalità e di pianificazione del rilascio.
