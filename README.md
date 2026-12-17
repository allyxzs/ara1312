# ARA 1312 — Museum Archive

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![ARA 1312 demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="ARA 1312 logo">

**Every box on the technical-reserve shelf, audited before it is forgotten.**

ARA 1312 · Arquivo de Museus — preserva registros e metadados de museus (família ARA 13xx).
A local, private agent that audits museum catalogue records and their metadata:
field completeness, duplicate ids, preservation risk by file format, missing or
weak checksums, and unknown rights — with a 0–100 score per record and a summary.
The web UI is a dark indigo dashboard whose hero component is the technical-reserve
shelves: one archive box per record, its height showing the preservation score.

## What it does

- Input JSON: `{"records":[{"id","title","creator","year","format","checksum","location","rights"}]}`.
- Completeness: share of the 8 fields filled, per record and on average.
- Duplicate ids, missing/weak checksum (< 32 chars), unknown rights
  (`""`, `?`, `unknown`, `desconhecido`, `desconocido`, …) and invalid years.
- Format preservation risk from a built-in heuristic table:
  low (tiff, pdf/a, jpeg, png, wav, flac, mp4, txt, csv, json…),
  medium (pdf, docx, xlsx, mp3, mov, psd…),
  high (doc, wmv, swf, flv, rm, wma…), unknown formats flagged.
- Score starts at 100 and loses points per issue: missing id −25, title −20,
  format −15, checksum −15, creator/year/location/rights −10 each,
  duplicate id −20, high format risk −15, unknown format −10,
  medium format risk −7, weak checksum −7, invalid year −10 (clamped at 0).
  Grades: good ≥ 85, attention ≥ 65, risk ≥ 40, critical < 40.
- Reports are sorted worst-first, so the shelf shows what needs care first.

## Demo (real output, fictional fixed data, offline)

```text
$ ./bin/ara1312 demo
ARA 1312 — Museum Archive (demo, 2026-12-17)
- MUS-0005  swf    score  30  critical  completeness  37.5%  risk high    missing_creator,missing_year,missing_checksum,missing_location,unknown_rights,high_format_risk
- MUS-0006  doc    score  50  risk      completeness  87.5%  risk high    missing_checksum,duplicate_id,high_format_risk
- MUS-0004  wmv    score  68  attention completeness  87.5%  risk high    unknown_rights,weak_checksum,high_format_risk
- MUS-0007  png    score  70  attention completeness  62.5%  risk low     missing_creator,missing_year,missing_location
- MUS-0006  pdf    score  73  attention completeness 100.0%  risk medium  duplicate_id,medium_format_risk
- MUS-0002  jpeg   score  85  good      completeness  87.5%  risk low     missing_checksum
- MUS-0001  tiff   score  100  good      completeness 100.0%  risk low
- MUS-0003  wav    score  100  good      completeness 100.0%  risk low
records 8 · mean score 72.0 · mean completeness 82.8% · duplicates [MUS-0006] · missing checksum 3 · unknown rights 2 · high format risk 3
```

![ARA 1312 print](assets/print.png)

![Preservation score chart](assets/grafico.svg)

## How to run

Requires Go 1.22+ (standard library only, zero dependencies).

```sh
./bin/ara1312 demo                          # deterministic offline demo
./bin/ara1312 demo --lang pt                # CLI title in pt/es too
./bin/ara1312 audit exemplo/registros.json  # audit your own export
./bin/ara1312 grafico assets/grafico.svg    # regenerate the chart (deterministic)
./bin/ara1312 serve                         # web UI at http://127.0.0.1:13120
./bin/ara1312 --version
make test                                   # go vet + go test
make check                                  # tests + chart diff + demo + example
```

The web interface is fully trilingual (EN/PT/ES): visible language selector,
preference saved in `localStorage`, English by default, document `lang` follows.

## API (127.0.0.1:13120 only)

- `GET /api/health` → `{"ok":true,"agente":"ara1312","porta":13120}`
- `GET /api/demo` → audit summary of the fixed demo records
- `POST /api/audit` with `{"records":[...]}` → audit summary JSON
  (per-record score, grade, completeness, format risk and issue codes)

## Tests

`go test ./... -count=1` covers format-risk classification, demo audit
(duplicates, missing checksums, unknown rights, worst-first order), scoring
rules and clamping, deterministic chart, the HTTP API, and trilingual
coverage: the three UI dictionaries must have identical key sets, the
selector/localStorage must be present, and the three READMEs must exist
and link to each other.

## Privacy

Local and private by design: the server binds only to `127.0.0.1:13120`,
there is no CDN, no external network, no telemetry, and catalogue data never
leaves your machine. Go standard library only.

## Honest limits

This is a local metadata audit of the records you provide. It is **not a
backup** and does not copy or repair files; it does not open your files or
verify their contents against the checksum (it only checks that a checksum
field is present and plausibly long); the format-risk table is a heuristic,
not a preservation plan; and flagging unknown rights is **not a legal
opinion** on copyright or donor agreements — consult your institution's
documentation and legal counsel for rights decisions.

## License

MIT — Copyright (c) 2026 allyxzs. See [LICENSE](LICENSE).
