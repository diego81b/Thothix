# Aggiornamento delle versioni e ambiente Docker di sviluppo di Thothix

Questo documento registra l'analisi del 2026-12-24. Il lavoro ha prodotto requisiti, architettura e le issue #16-#29, ordinate sul Thothix Board. Nessun codice è stato modificato.

## Obiettivo

Il progetto era fermo da luglio 2025. Le versioni erano indietro, un database nuovo restava senza tabelle, l'ambiente di sviluppo non riavviava l'API al salvataggio dei file e non esisteva un modo controllato per pubblicare in produzione. L'obiettivo è portare il progetto a versioni attuali (Go 1.27.5, Postgres 17.12, golangci-lint 2.16.0, librerie Go aggiornate), creare lo schema all'avvio, rendere la CI affidabile e predisporre il deploy in produzione su Coolify con OpenTofu, con rilascio tramite tag.

## Decisioni

Le decisioni che hanno cambiato il perimetro vengono per prime.

Il gestore di segreti è stato rimosso del tutto, non solo dalla produzione. Il codice non lo usava e non custodiva segreti di progetto. La prima versione dell'analisi lo voleva come profilo opzionale in sviluppo.

Il deploy segue il modello già usato in un altro progetto dello stesso proprietario. C'è un solo ambiente, `prod`, creato con OpenTofu su Coolify e aggiornato dal ramo `production`. Il rilascio parte da un tag `vX.Y.Z` su `main`, e il ramo si sposta solo se la CI è verde. Non è previsto uno staging.

Il dominio pubblico di produzione resta spento finché la correzione dei permessi non è chiusa. Il primo deploy crea database e API senza esporli.

La correzione dei permessi e delle relazioni tra utenti, progetti e canali è fuori da questo giro e ha un giro dedicato.

Lo schema si crea all'avvio con AutoMigrate di GORM, senza migrazioni versionate.

Il workflow che creava commit e tag automatici a ogni merge su `main` viene tolto. Il tag lo crea una persona.

I valori dei segreti non passano per il repository né per l'output. Li inserisce la persona che esegue il deploy.

## Ordine di esecuzione

Le dipendenze fissano l'ordine. La correzione dell'autenticazione e Postgres 17.12 partono per primi, in parallelo. Seguono la rimozione del gestore di segreti, poi Go con la CI riparata e la creazione delle tabelle. Con questi chiusi partono le librerie, l'ambiente di sviluppo e il compose di produzione, che dipende anche dalla CI riparata. Chiudono OpenTofu e il rilascio con tag.

## Verifiche

Il lavoro è stato solo di analisi. Non ci sono commit, revisioni di codice o test sul repository.

Alcune prove sono state eseguite su copie temporanee fuori dal repository, con container e rete poi rimossi e con valori fittizi. Hanno riguardato il comportamento dell'autenticazione, la creazione di otto tabelle su un Postgres 17.12 vuoto con riavvio, il blocco all'avvio quando manca una variabile di produzione e la configurazione OpenTofu con provider simulato, validata con quattro casi di test senza credenziali. La suite Go esistente risulta verde con Go 1.27.5. I difetti della CI sono stati letti nel codice, non eseguiti. Nulla è stato provato su un Coolify reale.

Nessuno dei 36 criteri di accettazione è ancora soddisfatto nel progetto. Le prove riguardano prototipi, non il codice definitivo.

L'analisi ha trovato difetti in sei categorie: autenticazione, controllo degli accessi, verifica dei webhook, dati sensibili nei log, esposizione di credenziali nel repository ed esposizione della produzione. Nessuno è ancora corretto nel codice. Ciascuno ha una correzione pianificata in una delle issue.

## Aperto

Restano aperti, per il giro successivo: permessi e relazioni di progetti e canali, gli endpoint dell'utente corrente e di sincronizzazione, la sincronizzazione degli utenti dai webhook di Clerk e la correzione dei permessi che sblocca il dominio pubblico.

Un vincolo è ancora aperto. Il compose di produzione non deve esporre l'API da solo, e un test automatico deve impedirlo. Il test non è ancora scritto.

Restano accettati alcuni rischi. La prima esecuzione su Coolify reale non è stata provata, quindi la guida prevede controlli dopo il primo apply. I riferimenti tra tabelle restano testo senza chiavi esterne, da rivedere con i permessi. Il token di amministrazione di Coolify resta solo sul PC che esegue il deploy. La documentazione API in produzione va corretta quando esisterà un client web.

Non sono state eseguite le fasi di implementazione, revisione, test di sicurezza, QA, documentazione e rilascio.
