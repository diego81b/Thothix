# Issue #16: rifiutare i token Clerk non validi

Questo documento registra il run dell'issue #16, chiuso il 2026-12-27. Il run corregge le route protette, che accettavano richieste con un token che Clerk aveva rifiutato, e in più mette in sicurezza il webhook di Clerk, per due estensioni di perimetro decise durante il run. Le modifiche risultano nel commit `005144d` su `dev`, dal log di git; il messaggio del commit cita solo il rifiuto dei token. Il repository è pubblico: il documento riporta categorie e conseguenze, senza passi di riproduzione né valori di segreti.

## Obiettivo

Una richiesta con token rifiutato da Clerk deve ricevere 401 e non deve raggiungere la route. Il difetto era già nella valutazione dell'issue #33 (P2 e F1 in `docs/BACKEND_ARCHITECTURE_REVIEW.md`), e la #16 è stata riaperta per tracciarlo. Il middleware lasciava proseguire la richiesta anche dopo il rifiuto, quindi la route successiva rispondeva con il proprio stato e sostituiva il 401. Il middleware non aveva test.

## Esito

Il difetto di autenticazione è corretto e coperto da test. Il webhook di Clerk rifiuta ogni richiesta quando il segreto non è configurato e legge al massimo 1 MB di corpo. Il rilascio in produzione attende la #23.

## Decisioni

- **Perimetro esteso, D1.** Il webhook di Clerk rifiuta ogni richiesta quando il segreto non è configurato. La issue non lo chiedeva. La valutazione dell'issue #33 lo assegna alla #16 (F1), e la persona ha scelto di includerlo in questo run.
- **Perimetro esteso, D2.** Il corpo del webhook è limitato a 1 MB. Il difetto esisteva già prima del run. La revisione di sicurezza lo ha segnalato, e la persona ha scelto di correggerlo ora.
- **Richiesta troppo grande, D3.** Un corpo oltre il limite riceve 400 attraverso il percorso di errore di lettura già presente, non un 413 nuovo. È la modifica più piccola che soddisfa il requisito.
- **Formato della firma del webhook, lasciato alla #31.** Anche prima della correzione, con un segreto configurato, il webhook rifiutava le consegne vere di Clerk, perché il formato della firma non è quello atteso. Dopo la correzione nessuna configurazione accetta quelle consegne. La correzione spetta alla #31, che rimuove questo codice: sistemarla qui allargherebbe una modifica di sicurezza.
- **Rilascio in produzione, condizione sulla #23.** L'immagine di produzione dell'API non ha i certificati CA, quindi probabilmente non riesce a scaricare le chiavi di Clerk. Dopo questa correzione, in produzione gli utenti validi riceverebbero 401. È una deduzione dal codice, non provata sull'immagine. Non rilasciare in produzione prima della #23. Lo sviluppo non è bloccato.

## Cosa è stato scritto

- `backend/internal/shared/middleware/clerk_auth.go`: controllo di rifiuto del token nel middleware delle route protette, blocco del webhook senza segreto, limite di 1 MB sul corpo del webhook.
- `backend/internal/shared/middleware/clerk_auth_test.go` (nuovo): 12 casi in tre test. Il test delle route copre quattro casi di token rifiutato e tre di controllo, cioè token assente, illeggibile e valido. Il test del segreto copre il caso senza segreto e quello con segreto corretto. Il test del limite copre il limite esatto, un byte oltre e un corpo molto più grande.
- `CHANGELOG.md`: una voce sotto `Unreleased`, scritta in fase di implementazione.

Nessun endpoint, tabella, dipendenza o variabile di ambiente cambia.

## Problemi emersi

- **Autenticazione, critico, corretto.** Le richieste con token rifiutato raggiungevano le route protette. Corretto nel middleware, con test che verificano che la route non venga eseguita.
- **Webhook senza segreto, alto, corretto (D1).** Con segreto non configurato il webhook accettava richieste non autentiche. Ora le rifiuta.
- **Corpo del webhook senza limite, medio, corretto (D2).** Il webhook leggeva in memoria l'intero corpo prima di verificare la firma. Ora il limite è 1 MB.
- **Formato della firma del webhook, medio, aperto alla #31.** Le consegne vere di Clerk vengono rifiutate, come già prima della correzione.
- **Certificati CA dell'immagine di produzione, alto, aperto alla #23.** Condizione per il rilascio in produzione.
- **Revisione del codice, bassi, accettati.** Quattro segnalazioni. Due riguardano codice preesistente fuori dal perimetro: il controllo dell'applicazione che ha emesso il token non è presente (lasciato alla #31), e un errore nella chiamata ai dati utente viene ignorato senza log (lasciato alla #31). Una è il limite sul corpo, già chiuso da D2. Una è il linter non eseguito.
- **Revisione di sicurezza, medio, corretto, con una segnalazione bassa.** Il primo giro ha segnalato il limite sul corpo, chiuso da D2. Il ricontrollo ha lasciato una segnalazione bassa: il server non ha timeout di lettura, quindi molte richieste lente e grandi possono occupare memoria. Accettata, da chiudere con limiti sul proxy o con una issue dedicata ai timeout del server, prima dell'esposizione pubblica dell'API.
- **Altri rifiuti del webhook, basso, accettato.** Intestazioni mancanti, payload errato o evento vecchio fanno proseguire la richiesta fino all'handler, che aggiunge un secondo corpo di errore. Nessun dato cambia. Fuori perimetro.

## Verifiche

- I test sono stati scritti prima della correzione. Sul codice non corretto falliscono i quattro casi di token rifiutato e il caso senza segreto, perché la route viene eseguita e risponde 200. Il caso del corpo oltre il limite fallisce anch'esso, perché l'handler viene eseguito e il corpo viene letto per intero.
- Dopo la correzione `go test ./internal/shared/...` passa, con 12 casi nel pacchetto del middleware. `go vet` e `gofmt` sono puliti. Copertura di `clerk_auth.go`: 65 istruzioni su 125. Le parti non coperte sono il percorso di successo della chiamata ai dati utente e gli altri rifiuti del webhook, invariati dalla modifica.
- Verifica dei test: READY, nessun problema, anche dopo la correzione del limite.
- Revisione del codice: READY, con le quattro segnalazioni basse sopra. Ricontrollo READY.
- Revisione di sicurezza: SECURE, sia al primo giro sia al ricontrollo.
- Non verificato: il linter. Sulla macchina locale è installata la 1.64.8, mentre il progetto richiede la 2.16.0. `golangci-lint` non è stato eseguito, e la verifica è lasciata alla CI.
- Non verificato: il comportamento dell'immagine di produzione, cioè la deduzione del punto sulla #23.
- Non verificato: se qualche ambiente è raggiungibile dall'esterno. Questo dato pesa sulla gravità reale del difetto di autenticazione.

## Aperto

- **#23, certificati CA.** Va chiusa prima di qualunque rilascio in produzione.
- **#31, webhook e autenticazione.** Il formato della firma del webhook, la rimozione di questo codice, il controllo dell'applicazione emittente del token e il log dell'errore nella chiamata ai dati utente.
- **Linter.** `golangci-lint` 2.16.0 non è stato eseguito in locale.

Nessuna domanda aperta e nessun vincolo aperto restano nel registro del run.

## Rischi accettati

- Il webhook con segreto configurato rifiuta le consegne vere di Clerk fino alla #31.
- Il webhook senza segreto non accetta più nulla, quindi non esiste una configurazione che lo faccia funzionare con Clerk fino alla #31.
- Richieste lente e grandi sul webhook possono occupare memoria fino a quando non ci sono limiti di tempo sul server o sul proxy.
- Il linter non è stato eseguito in locale.

## Fasi non eseguite

Il run ha coperto le aree sviluppo e revisione. Non sono state eseguite l'area analisi, che si è appoggiata alla valutazione dell'issue #33, e l'area consegna: non ci sono piano di rilascio, documentazione di consegna né piano di prova manuale. La voce di CHANGELOG è stata scritta dall'implementazione. Nessun deployment.
