# Lemmary Engine {#lemmary-engine}

**Lemmary Engine** ist ein in Lemmary integrierter Anbieter: Er liest und
indiziert Dokumente auf der eigenen CPU des Servers, sodass sie ihn nie verlassen.
Er braucht keine Adresse, keinen API-Schlüssel und keinen zweiten Container. Auch
im Image ist nichts davon enthalten: Seine Engines und Modelle werden
heruntergeladen, sobald Sie sie gewählt und ihre Lizenzen akzeptiert haben, und
jede Datei wird gegen einen festgelegten SHA-256 geprüft.

Er übernimmt OCR und Embeddings. Extraktion, „KI fragen“ und Deep Research
brauchen weiterhin ein Sprachmodell, fügen Sie daneben also einen weiteren
Anbieter für die **Allgemeine KI** hinzu.

## Was er ausführt {#what-it-runs}

| Aufgabe | Modell-ID | Engine | Download | Lizenz |
| --- | --- | --- | --- | --- |
| OCR | `tesseract` | [LiteParse](https://github.com/run-llama/liteparse) mit Tesseract, Englisch, Deutsch und Russisch | etwa 23 MB | Apache 2.0 |
| OCR, optional | `ocria-nano` | LiteParse mit OCRia-nano 1.5.0 auf ONNX Runtime | etwa 72 MB zusätzlich | [OCRia-nano-1 Model License](#licences) |
| Embeddings | `embeddinggemma-300m` | `llama-server` von llama.cpp mit EmbeddingGemma-300M (Q8_0) | etwa 356 MB | [Gemma-Nutzungsbedingungen](#licences) |

LiteParse liest die eigene Textebene eines PDFs, wo es eine gibt, und führt OCR
nur auf den Seiten ohne aus. EmbeddingGemma ist mehrsprachig: Eine Frage in einer
Sprache findet ein Dokument, das in einer anderen geschrieben ist.

## Einrichtung {#setting-it-up}

1. Wählen Sie unter **Admin → KI → Anbieter** **Anbieter hinzufügen**, wählen Sie
   **Lemmary Engine** und speichern Sie. Die Einrichtung öffnet sich. Es gibt
   eine Lemmary Engine pro Instanz: Steht sie in der Liste, ändern Sie sie über
   **Verwalten** in ihrer Zeile.
2. Sie listet auf, was heruntergeladen wird und wie groß es ist. Noch wird nichts
   heruntergeladen.
3. **Lizenzen.** Embeddings: Akzeptieren Sie die Gemma-Nutzungsbedingungen oder
   überspringen Sie Embeddings und suchen Sie nur nach Stichworten. OCR:
   Akzeptieren Sie die OCRia-nano-Lizenz für das bessere Modell, verwenden Sie
   Tesseract oder belassen Sie OCR bei dem Anbieter, auf dem es bereits läuft.
   Wer Tesseract wählt, wird noch einmal gefragt und sieht, was es kostet: Es ist
   schneller, übersieht auf Scans aber weit mehr Wörter (siehe
   [Geschwindigkeit und Ressourcen](#speed-and-resources)).
   Die Open-Source-Teile (LiteParse, Tesseract und seine Sprachdaten, llama.cpp,
   ONNX Runtime) erfordern keine Zustimmung.
4. **Download.** Jede Datei zeigt ihren Fortschritt. Sie können die Einrichtung
   schließen: Die Downloads laufen weiter, und die Anbieterzeile zeigt sie an.
5. Sobald alle Dateien eines Modells geprüft sind, wird seine Aufgabe unter
   **Admin → KI → Modelle** daran gebunden. Vorher wird nichts gebunden.

Die Zeile zeigt **Einrichtung nötig**, solange sie nichts bereitstellt, und
andernfalls, was sie bereitstellt. **Verwalten** öffnet die Einrichtung erneut,
um die OCR-Engine zu wechseln oder eine übersprungene Lizenz zu akzeptieren.

Auf einer frischen Installation führt die Option **Auf diesem Server** im
Einrichtungsassistenten dieselbe Einrichtung aus und fragt danach nach dem
Anbieter für die Allgemeine KI.

### Aus `.env` {#from-env}

Der Anbieter lässt sich wie die gehosteten beim ersten Start auch aus der
Umgebung vorbelegen:

```bash
OCR_SDK=lemmary_local_ai
OCR_MODEL=ocria-nano                    # Standard; oder tesseract
AI_EMBEDDING_SDK=lemmary_local_ai          # EmbeddingGemma, sein einziges Modell
LOCAL_AI_ACCEPT_LICENCES=gemma,ocria    # gemma, ocria oder beide
```

`LOCAL_AI_ACCEPT_LICENCES` ist Ihre Zustimmung zu [den Lizenzen](#licences) und
wird wie die eines Admins gespeichert; ein Modell, dessen Lizenz dort fehlt,
verhindert den Start. Der erste Start bindet OCR und Embeddings, und die
Downloads beginnen sofort. Bis die für OCR da sind, wartet die Verarbeitung,
statt Dokumente fehlschlagen zu lassen. Sprachmodelle bleiben Sache des
`AI_SDK`-Anbieters.

## Lizenzen {#licences}

**EmbeddingGemma** ist ein Modell von Google unter den
[Gemma-Nutzungsbedingungen](https://ai.google.dev/gemma/terms). Es darf für jeden
Zweck genutzt werden, auch kommerziell, solange die
[Richtlinie zu verbotenen Nutzungen](https://ai.google.dev/gemma/prohibited_use_policy)
eingehalten und die Bedingungen mit dem Modell weitergegeben werden.

**OCRia-nano** ist das OCR-Modell von LlamaIndex unter der
[OCRia-nano-1 Model License](https://huggingface.co/llamaindex/OCRia-nano/raw/v1.5.0/LICENSE),
die die Einrichtung vollständig anzeigt. Es ist kostenlos für die private
Nutzung, für die Forschung und für Organisationen mit weniger als 2 Mio. US-Dollar
Jahresumsatz **und** weniger als 2 Mio. US-Dollar eingeworbener Finanzierung. Es
darf nie für einen Dienst oder als Teil eines Dienstes genutzt werden, der mit
LlamaParse oder LlamaCloud konkurriert. Tesseract ist die Alternative, wenn diese
Bedingungen nicht passen.

Jede Zustimmung wird mit den Daten der Instanz gespeichert und ist damit in ihren
Sicherungen enthalten: welche Lizenz, welche Version, wer sie akzeptiert hat und
wann. Für eine neue Version einer Lizenz wird erneut gefragt.

## Geschwindigkeit und Ressourcen {#speed-and-resources}

Gemessen auf vier Kernen:

- **Embeddings:** etwa 0,7 s für ein durchschnittliches Dokument und etwa 0,4 GB
  Arbeitsspeicher, solange `llama-server` läuft. Er läuft nur, solange Embeddings
  an diesen Anbieter gebunden sind, und mit `LOCAL_AI_IDLE_MINUTES` nur, solange
  er gebraucht wird: Die nächste Suche oder das nächste Dokument nach einer
  Pause wartet, bis er wieder gestartet ist, deutlich unter einer Sekunde bei
  warmem Datenträger, einige Sekunden kalt. OCR belegt Speicher nur, während
  es ein Dokument liest.
- **OCR:** etwa 0,6 s pro Seite mit Tesseract und 1,2 s mit OCRia-nano. Bei 23
  deutschen Rechnungen, gescannt mit 200 dpi, behielt Tesseract 78 % der Wörter
  und OCRia-nano 99,8 %.
- OCR liest jeweils ein Dokument, verteilt auf die unten angegebenen Threads.

| Variable | Standard | |
| --- | --- | --- |
| `LOCAL_AI_THREADS` | der kleinere Wert aus 4 und der Zahl der Kerne | CPU-Threads für OCR und Embeddings |
| `LOCAL_AI_IDLE_MINUTES` | nicht gesetzt: hält nie an | `llama-server` nach so vielen Minuten ohne Anfrage beenden und seinen Speicher freigeben |
| `LOCAL_AI_DIR` | `/app/local_ai` im Image, sonst `local_ai` im Arbeitsverzeichnis | Wohin die Downloads gehen |
| `LOCAL_AI_MIRROR_URL` | nicht gesetzt | Jeden Download stattdessen von diesem Ursprung laden |

`OCR_TIMEOUT_SEC` (90 s) reicht mit OCRia-nano für etwa 70 Seiten.

## Wo die Dateien liegen {#where-the-files-go}

Downloads gehen nach `LOCAL_AI_DIR`, außerhalb von `pb_data`, sodass Sicherungen,
Exporte und ein [verschlüsselter Tresor](/de/encryption) sie nie enthalten. Mit
allem ausgewählt sind es etwa 0,45 GB.

Hängen Sie dort ein Volume ein; `docker-compose.yml` tut das (`local_ai`). Ohne
eines hat ein neu erstellter Container die Dateien verloren und lädt sie beim
Start erneut herunter: Bei jedem Start wird ein Modell, an das eine Aufgabe
gebunden ist, heruntergeladen, wenn seine Dateien fehlen und seine Lizenz
akzeptiert wurde. So wird auch ein Download fertig, den ein Neustart
unterbrochen hat.

## Offline-Installationen und Mirrors {#offline-installs-and-mirrors}

Eine Datei, die bereits unter ihrem ursprünglichen Dateinamen und mit dem
richtigen SHA-256 in `LOCAL_AI_DIR/downloads/` liegt, wird verwendet, statt
heruntergeladen zu werden. Für eine Installation ohne Internetzugang kopieren Sie
die Dateien dorthin und führen die Einrichtung wie gewohnt aus. Sie stammen von
GitHub (llama.cpp, `lit` von LiteParse, die Sprachdaten von Tesseract, ONNX
Runtime) und Hugging Face (EmbeddingGemma, OCRia-nano);
`backend/internal/localai/manifest.go` listet jede URL und Prüfsumme auf.

`LOCAL_AI_MIRROR_URL` leitet stattdessen jeden Download an einen Mirror um und
behält den ursprünglichen Host als erstes Pfadsegment:
`https://huggingface.co/a/b` wird von `<mirror>/huggingface.co/a/b` geladen.
Die Prüfsummen bleiben dieselben.

## Umstieg {#switching-to-it}

Das Binden der Embeddings an EmbeddingGemma bettet das ganze Archiv einmal im
Hintergrund neu ein; bis ein Dokument fertig ist, wird es per Stichwort gefunden.
Ein späterer erneuter Modellwechsel tut dasselbe. Bis das Archiv durch ist,
lastet `llama-server` bis zu `LOCAL_AI_THREADS` Kerne aus, ohne dass ein Dokument
als in Verarbeitung erscheint; **Admin → Wartung → Embeddings** zeigt, wie viele
noch fehlen.

Die Lemmary Engine ersetzt Lemmary Local AI, die separate App für einen Mac oder
einen Linux-GPU-Server. Ein für diese App eingerichteter Anbieter wird beim
Upgrade umgewandelt und behält seine Zeile: Seine Adresse entfällt, ebenso seine Bindungen an Modelle, die der
integrierte Anbieter nicht hat (das Textmodell, `BAAI/bge-m3`, Apple Vision,
LightOnOCR-2). Die Suche fällt auf Stichworte zurück, nichts Gespeichertes geht
verloren, und die Zeile zeigt **Einrichtung nötig**, bis Sie ihre Einrichtung
ausführen.

Es gibt kein lokales Textmodell, keine GPU-Unterstützung und kein Apple Vision:
Diese sind bei jener App geblieben.
