# ARA 1312 — Arquivo de Museus

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![Demo do ARA 1312](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="Logo do ARA 1312">

**Cada caixa da prateleira da reserva técnica, auditada antes de ser esquecida.**

ARA 1312 · Arquivo de Museus — preserva registros e metadados de museus (família ARA 13xx).
Agente local e privado que audita registros de catálogo de museu e seus metadados:
completude dos campos, ids duplicados, risco de preservação por formato de arquivo,
checksums ausentes ou fracos e direitos desconhecidos — com nota de 0 a 100 por
registro e um resumo. A interface web é um dashboard escuro índigo cujo componente-herói
são as prateleiras da reserva técnica: uma caixa de arquivo por registro, com a altura
mostrando a nota de preservação.

## O que faz

- Entrada JSON: `{"records":[{"id","title","creator","year","format","checksum","location","rights"}]}`.
- Completude: fração dos 8 campos preenchidos, por registro e na média.
- Ids duplicados, checksum ausente/fraco (< 32 caracteres), direitos desconhecidos
  (`""`, `?`, `unknown`, `desconhecido`, `desconocido`, …) e anos inválidos.
- Risco de preservação do formato por tabela heurística embutida:
  baixo (tiff, pdf/a, jpeg, png, wav, flac, mp4, txt, csv, json…),
  médio (pdf, docx, xlsx, mp3, mov, psd…),
  alto (doc, wmv, swf, flv, rm, wma…), formatos desconhecidos sinalizados.
- A nota começa em 100 e perde pontos por problema: sem id −25, sem título −20,
  sem formato −15, sem checksum −15, sem criador/ano/localização/direitos −10 cada,
  id duplicado −20, risco alto de formato −15, formato desconhecido −10,
  risco médio de formato −7, checksum fraco −7, ano inválido −10 (mínimo 0).
  Graus: bom ≥ 85, atenção ≥ 65, risco ≥ 40, crítico < 40.
- Relatórios ordenados do pior para o melhor: a prateleira mostra primeiro o que precisa de cuidado.

## Demo (saída real, dados fictícios fixos, offline)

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

![Print do ARA 1312](assets/print.png)

![Gráfico de notas de preservação](assets/grafico.svg)

## Como rodar

Requer Go 1.22+ (só biblioteca padrão, zero dependências).

```sh
./bin/ara1312 demo                          # demo offline determinística
./bin/ara1312 demo --lang pt                # título da CLI também em pt/es
./bin/ara1312 audit exemplo/registros.json  # audite sua própria exportação
./bin/ara1312 grafico assets/grafico.svg    # regenera o gráfico (determinístico)
./bin/ara1312 serve                         # interface web em http://127.0.0.1:13120
./bin/ara1312 --version
make test                                   # go vet + go test
make check                                  # testes + diff do gráfico + demo + exemplo
```

A interface web é totalmente trilíngue (EN/PT/ES): seletor de idioma visível,
preferência salva em `localStorage`, inglês por padrão, `lang` do documento acompanha.

## API (só 127.0.0.1:13120)

- `GET /api/health` → `{"ok":true,"agente":"ara1312","porta":13120}`
- `GET /api/demo` → resumo da auditoria dos registros fixos da demo
- `POST /api/audit` com `{"records":[...]}` → resumo da auditoria em JSON
  (nota, grau, completude, risco de formato e códigos de problema por registro)

## Testes

`go test ./... -count=1` cobre a classificação de risco de formato, a auditoria
da demo (duplicados, checksums ausentes, direitos desconhecidos, ordem do pior
primeiro), as regras de nota e o corte em zero, o gráfico determinístico, a API
HTTP e a cobertura trilíngue: os três dicionários da interface precisam ter os
mesmos conjuntos de chaves, o seletor/localStorage precisa existir e os três
READMEs precisam existir e se linkar.

## Privacidade

Local e privado por desenho: o servidor escuta só em `127.0.0.1:13120`, sem CDN,
sem rede externa, sem telemetria, e os dados do catálogo nunca saem da sua
máquina. Só biblioteca padrão do Go.

## Limites honestos

Isto é uma auditoria local dos metadados que você fornece. **Não é backup** e
não copia nem repara arquivos; não abre seus arquivos nem confere o conteúdo
deles com o checksum (só verifica se o campo existe e tem tamanho plausível);
a tabela de risco de formato é uma heurística, não um plano de preservação; e
sinalizar direitos desconhecidos **não é parecer jurídico** sobre direitos
autorais ou acordos com doadores — consulte a documentação da instituição e
assessoria jurídica para decisões de direitos.

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja [LICENSE](LICENSE).
