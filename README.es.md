# ARA 1312 — Archivo de Museos

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![Demo de ARA 1312](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="Logo de ARA 1312">

**Cada caja del estante de la reserva técnica, auditada antes de ser olvidada.**

ARA 1312 · Arquivo de Museus — preserva registros e metadados de museus (família ARA 13xx).
Agente local y privado que audita registros de catálogo de museo y sus metadatos:
completitud de los campos, ids duplicados, riesgo de preservación por formato de
archivo, checksums ausentes o débiles y derechos desconocidos — con nota de 0 a
100 por registro y un resumen. La interfaz web es un panel oscuro índigo cuyo
componente héroe son los estantes de la reserva técnica: una caja de archivo por
registro, con la altura mostrando la nota de preservación.

## Qué hace

- Entrada JSON: `{"records":[{"id","title","creator","year","format","checksum","location","rights"}]}`.
- Completitud: fracción de los 8 campos completados, por registro y en promedio.
- Ids duplicados, checksum ausente/débil (< 32 caracteres), derechos desconocidos
  (`""`, `?`, `unknown`, `desconhecido`, `desconocido`, …) y años inválidos.
- Riesgo de preservación del formato según una tabla heurística incorporada:
  bajo (tiff, pdf/a, jpeg, png, wav, flac, mp4, txt, csv, json…),
  medio (pdf, docx, xlsx, mp3, mov, psd…),
  alto (doc, wmv, swf, flv, rm, wma…), formatos desconocidos señalados.
- La nota empieza en 100 y pierde puntos por problema: sin id −25, sin título −20,
  sin formato −15, sin checksum −15, sin creador/año/ubicación/derechos −10 cada uno,
  id duplicado −20, riesgo alto de formato −15, formato desconocido −10,
  riesgo medio de formato −7, checksum débil −7, año inválido −10 (mínimo 0).
  Grados: bueno ≥ 85, atención ≥ 65, riesgo ≥ 40, crítico < 40.
- Informes ordenados del peor al mejor: el estante muestra primero lo que necesita cuidado.

## Demo (salida real, datos ficticios fijos, sin conexión)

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

![Captura de ARA 1312](assets/print.png)

![Gráfico de notas de preservación](assets/grafico.svg)

## Cómo ejecutar

Requiere Go 1.22+ (solo biblioteca estándar, cero dependencias).

```sh
./bin/ara1312 demo                          # demo determinista sin conexión
./bin/ara1312 demo --lang es                # título de la CLI también en pt/es
./bin/ara1312 audit exemplo/registros.json  # audita tu propia exportación
./bin/ara1312 grafico assets/grafico.svg    # regenera el gráfico (determinista)
./bin/ara1312 serve                         # interfaz web en http://127.0.0.1:13120
./bin/ara1312 --version
make test                                   # go vet + go test
make check                                  # pruebas + diff del gráfico + demo + ejemplo
```

La interfaz web es totalmente trilingüe (EN/PT/ES): selector de idioma visible,
preferencia guardada en `localStorage`, inglés por defecto, el `lang` del
documento acompaña.

## API (solo 127.0.0.1:13120)

- `GET /api/health` → `{"ok":true,"agente":"ara1312","porta":13120}`
- `GET /api/demo` → resumen de la auditoría de los registros fijos de la demo
- `POST /api/audit` con `{"records":[...]}` → resumen de la auditoría en JSON
  (nota, grado, completitud, riesgo de formato y códigos de problema por registro)

## Pruebas

`go test ./... -count=1` cubre la clasificación de riesgo de formato, la
auditoría de la demo (duplicados, checksums ausentes, derechos desconocidos,
orden del peor primero), las reglas de nota y el corte en cero, el gráfico
determinista, la API HTTP y la cobertura trilingüe: los tres diccionarios de
la interfaz deben tener los mismos conjuntos de claves, el
selector/localStorage debe existir y los tres README deben existir y enlazarse.

## Privacidad

Local y privado por diseño: el servidor escucha solo en `127.0.0.1:13120`, sin
CDN, sin red externa, sin telemetría, y los datos del catálogo nunca salen de tu
máquina. Solo biblioteca estándar de Go.

## Límites honestos

Esto es una auditoría local de los metadatos que aportas. **No es una copia de
seguridad** y no copia ni repara archivos; no abre tus archivos ni comprueba su
contenido con el checksum (solo verifica que el campo exista y tenga un tamaño
plausible); la tabla de riesgo de formato es una heurística, no un plan de
preservación; y señalar derechos desconocidos **no es un dictamen jurídico**
sobre derechos de autor o acuerdos con donantes — consulta la documentación de
la institución y asesoría jurídica para decisiones de derechos.

## Licencia

MIT — Copyright (c) 2026 allyxzs. Ver [LICENSE](LICENSE).
