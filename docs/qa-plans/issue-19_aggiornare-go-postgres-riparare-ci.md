# QA Plan — Aggiornare Go e Postgres e riparare la CI

_Manual verification and its setup. Complements the acceptance criteria in this issue — it does not replace them: the `AC-n` list stays the developer's to satisfy._

## Core
**Fixes:** Go 1.27.5, Postgres 17.12 e golangci-lint 2.16.0 sono allineati ovunque, la CI su `dev` torna attendibile e un database nuovo nasce con le estensioni pronte.
**Must hold:** 1. con una versione del linter diversa da 2.16.0, `npm run lint` si ferma e indica quale installare (AC-7) · 2. un push su `dev` completa tutti i job della CI (AC-8) · 3. un database nuovo nasce con `uuid-ossp`, `pg_trgm` e `unaccent` (AC-4)
**Proved by:** MT1, MT2; AC-4 automatico

## Preparation
| Need | For | Done by |
|------|-----|---------|
| PC con golangci-lint v1 installato, e uno senza golangci-lint | MT1 | developer |
| golangci-lint 2.16.0 installato sul PC | RT2 | developer |
| la modifica inviata al ramo `dev` | MT2 | developer |
| Docker Desktop acceso | RT1, RT3 | developer |

## Manual Test Cases
| ID | Checks | Who | Setup | Preconditions | Steps | Expected result |
|----|--------|-----|-------|---------------|-------|-----------------|
| MT1 | AC-7 | QA + prep | Terminale nella cartella del progetto · golangci-lint v1 installato, vedi Preparation · repeat with: golangci-lint non installato | golangci-lint v1 installato sul PC, oppure assente nella variante | 1. Esegui `npm run lint` nella cartella del progetto e leggi il messaggio finale. | il comando si ferma con errore e mostra la versione attesa 2.16.0, quella trovata e il comando di installazione |
| MT2 | AC-8 | QA + prep | Browser: interfaccia web di GitHub, scheda Actions del repository · sessione singola | la modifica è stata inviata al ramo `dev`, vedi Preparation | 1. Apri l'ultima esecuzione per il ramo `dev` e leggi lo stato di ogni job. | tutti i job delle esecuzioni attivate dal push sono verdi, comprese le immagini Docker e la prova dello stack |

## Expected Behaviour Changes
| What you will see | Why it is intended | Case |
|-------------------|--------------------|------|
| `npm run lint` si ferma con errore se il linter manca o non è la 2.16.0, e indica il comando di installazione | il lint deve usare la stessa versione in locale e in CI | MT1 |

## Exploratory Charters
| ID | Area | Mission | What counts as a finding |
|----|------|---------|--------------------------|
| EC1 | script `lint` e `pre-commit` con linter in stati diversi | Per 30 minuti esegui `pre-commit` e `pre-commit:full` con golangci-lint 2.16.0, poi con la v1 e senza, e leggi ogni messaggio | messaggio che non dice la versione attesa o il comando di installazione, oppure un blocco con la versione giusta |

## Regression Retests
| ID | Retest | Impact |
|----|--------|--------|
| RT1 | Terminale nella cartella del progetto: esegui `npm run dev` e leggi che Postgres e l'API partono senza errori | high |
| RT2 | Terminale nella cartella del progetto: esegui `npm run pre-commit` con golangci-lint 2.16.0 e leggi che finisce senza errori | medium |
| RT3 | Terminale nella cartella del progetto: esegui `npm run test:integration` con Docker acceso e leggi che la suite termina senza errori | medium |

## Existing Manual Cases to Re-run
nessuno: nessun caso esistente copre le aree toccate da questa modifica

