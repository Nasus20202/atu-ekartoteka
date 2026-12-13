# Settlement PDF engine: evaluation

The spike behind design Decision 10. Removed with the change when it is
archived; the corpus and its README stay in
`internal/settlements/parse/testdata`.

## Method

Corpus: 137 files plus a 200-page document (see the testdata README): every
fixture the old unit tests and E2E specs build, the same content written by
hand with base-14, non-embedded and embedded single-byte fonts with a custom
encoding, `TJ` kerning, per-word and per-glyph placement, number columns on
uneven baselines, scaled and flipped matrices, rotated pages, LibreOffice
output, `mutool clean` and Ghostscript re-saves, an encrypted file and broken
files. Goldens come from the old `readPdfPages` and `toRows`.

For each candidate: rows of the Go `ToRows` port compared with the goldens
(text and page exact, `x` within 0.5), the same for the annual filter, items
matched by text (position and size within 0.01), rejection agreement, panics,
and time and memory for 200 pages (AMD Ryzen 5 3600, 12 threads). Readers
that return glyphs got the same regrouping into runs (a glyph continues a run
on the same baseline and size when it starts within 0.15 of the size from the
previous end), which is the best a native reader can do without PDF.js's own
rules.

## Results

| Candidate                                            | Rows equal (of 137) | Annual rows | Rejections agree | Items same text / same x,y / same w,h (of 6448) | Panics            | 200 pages, 1 core                 | cgo           | Binary (stripped, alone) | Licence          |
| ---------------------------------------------------- | ------------------- | ----------- | ---------------- | ----------------------------------------------- | ----------------- | --------------------------------- | ------------- | ------------------------ | ---------------- |
| PDF.js 6.5 (unpdf 2.2.3) in goja                     | **137**             | **137**     | 137              | **6448 / 6448 / 6448**                          | 0                 | 9.0-11.7 s; 2.5 s with 12 engines | no            | 11.9 MB with the bundle  | Apache-2.0 + MIT |
| PDF.js in QuickJS on wazero (fastschema/qjs)         | 137                 | 137         | 137              | 6448 / 6448 / 6448                              | 0                 | 9.8 s                             | no            | 7.0 MB + 0.6 MB bundle   | Apache-2.0 + MIT |
| PDFium in WebAssembly (klippa-app/go-pdfium, wazero) | 116                 | 111         | 137              | 3604 / 3312 / 3531                              | 0                 | 0.55 s, 500 MB RSS                | no            | 13.1 MB                  | Apache-2.0/BSD   |
| MuPDF 1.28 (structured text, as go-fitz exposes it)  | 121                 | 121         | 136              | 4761 / 4585 / 3837                              | 0                 | 1.2 s                             | yes (go-fitz) | 10.6 MB                  | AGPL-3.0         |
| dslipak/pdf (glyphs regrouped)                       | 107                 | 107         | 133              | 3192 / 2893 / 1737                              | 4 (AES, ASCIIHex) | 0.39 s                            | no            | 3.4 MB                   | BSD-3            |
| ledongthuc/pdf (glyphs regrouped)                    | 49                  | 49          | 137              | 1310 / 1010 / 664                               | 0                 | 0.39 s                            | no            | 3.4 MB                   | BSD-3            |

Where the native readers differ: PDF.js splits a row into separate items at
gaps and baseline shifts (number columns, the `columns` style) and keeps
spaces drawn as kerning inside one item; it treats rotated pages through the
viewport; LibreOffice tables wrap cells, and each reader cuts the wrapped
words differently. These are the layouts a legacy report generator produces,
so a native reader would need a re-implementation of PDF.js's text assembly
(`buildTextContentItem`, `compareWithLastPosition`), which is the part most
likely to drift.

## Decision

PDF.js in goja. It is the same code with the same inputs, so its items equal
the old ones bit for bit on every file, which no native reader came close to.
goja over QuickJS: same speed, no wasm/wazero version coupling, plain Go
stack traces, and `Interrupt` for cancellation. The bundle (`pdfjs.js.gz`,
570 kB) is built from the installed unpdf by `pdfjs/build/build.sh`; four
polyfills cover what goja lacks on the text path (TextDecoder/TextEncoder,
AbortController, structuredClone, a minimal ReadableStream).

No normalisation is needed: items are those of PDF.js. The Node-only options
PDF.js picks when `process` exists (`disableFontFace`, no system fonts, no
OffscreenCanvas or ImageDecoder) are set explicitly.

## Concurrency and limits

A goja runtime is single-threaded. `pdfjs.Reader` holds at most `Engines`
runtimes (default `GOMAXPROCS`), created on first use and reused; a request
waits for a free one, so concurrent uploads queue instead of multiplying
memory. A document longer than 8 pages is read in ranges on several engines
(each opens the document; the extra parse is cheap next to text extraction).
An engine that failed is dropped and replaced. `ReadPagesContext` stops
waiting, or interrupts the script, when the request is cancelled. The JS call
stack is capped so hostile nesting fails as an error, not a Go stack
overflow.

Memory: about 25 MB per idle engine; 106 MB RSS reading 200 pages on one
engine, 330 MB with 12. The old server capped a decompressed file at 20 MB
(`decode-upload.ts`); that cap stays in the use case. Speed: 2.5 s for 200
pages on 12 threads (Node: 0.5 s). Uploads are typically one or a few
printouts of tens of pages, so this is acceptable for an admin import, but
the import request needs a timeout of at least a minute on small machines.

## Addendum (2026-12-12): native reader replaces goja

After the rewrite shipped, the settlement preview was re-measured: goja
reads a one-page printout in ~112 ms against the old V8 server's ~19 ms,
and parallel preparation only amortised that. A spike of pdf_oxide (Rust
core, Go binding with a purego backend) read the same file in ~1.1 ms with
item-for-item identical output after the `pageHeight - y` conversion, and
document-level parity held exactly across the edge, reactpdf, resaved and
office-frame corpora (149 of 186 goldens byte-identical; the 33 divergent
ones are synthetic stress fixtures where oxide parses the logical strings
correctly and PDF.js fragmented them - see `defects-fixed.md`). The goja
engine, its PDF.js bundle and the dependency are deleted; the reader in
`internal/settlements/parse/native` is pdf_oxide only, the Docker image
(built on Debian glibc, run on distroless/cc) ships `libpdf_oxide.so` and
sets `PDF_OXIDE_LIB_PATH`. Truncated files (no `%%EOF`) are refused to keep
the old reader's answer. fpdf (a generator) and pdfcpu (raw content streams
only) were evaluated and rejected for this job.
