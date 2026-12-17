---
description: "Lemmary auf dem Mac als Menüleisten-App: kein Docker, das Archiv im Benutzerordner, lokale OCR und Suche auf Apple Silicon, Updates über die App."
---

# Lemmary für Mac {#lemmary-for-mac}

**Lemmary für Mac** ist ganz Lemmary in einer App für einen Mac mit Apple
Silicon: der Server, die Web-App und diese Dokumentation. Die App lebt in der
Menüleiste, startet den Server und öffnet Lemmary im Browser. Sonst ist nichts
zu installieren, kein Docker.

**[Neueste Version herunterladen](https://github.com/buldezir/lemmary/releases/latest)**
(`Lemmary-macOS-arm64.zip`)

Wer stattdessen `main` folgen möchte, wie es das Image `latest` tut, lädt den
[Build von main](https://github.com/buldezir/lemmary/releases/tag/macos-main)
herunter. Er aktualisiert sich auf jeden neueren Build von main, eine Version
nur auf neuere Versionen; zum Wechsel laden Sie die andere App herunter und
ersetzen die vorhandene.

## Installation {#installing}

1. Entpacken Sie die Datei, ziehen Sie **Lemmary.app** in **Programme** und
   öffnen Sie sie dort. Eine App, die am Ort des Downloads geöffnet wird, läuft
   aus einer temporären Kopie, die sich nicht selbst aktualisieren kann.
2. Der erste Start legt Ihr Admin-Konto an und öffnet Lemmary angemeldet im
   Browser, im [Einrichtungsassistenten](/de/setup#first-launch-setup-wizard).
   Wählen Sie **Auf diesem Server** für OCR und Suche auf dem Mac selbst, mit
   [Lemmary Engine](/de/local_ai).
3. Schalten Sie im Menüleisten-Fenster **Bei der Anmeldung öffnen** ein, damit
   Lemmary weiterläuft.

macOS fragt eventuell, ob Lemmary Geräte im lokalen Netzwerk finden darf: So
findet es [Netzwerkscanner](/de/scanning).

## Das Menüleisten-Fenster {#the-menu-bar-panel}

- **Lemmary öffnen** öffnet es im Browser, unter `http://localhost:8095`, und
  meldet Sie an.
- **Andere Geräte im Netzwerk zulassen** lässt Telefone und andere Computer es
  unter der angezeigten Adresse öffnen. Ausgeschaltet antwortet es nur auf
  diesem Mac. Passkeys brauchen auf jeder Adresse außer `localhost` HTTPS; ein
  anderes Gerät meldet sich daher mit Passwort an oder über einen Reverse-Proxy
  mit Zertifikat.
- **Daten** zeigt das Archiv im Finder, **Protokolle** das Protokoll des
  Servers.
- **Nach Updates suchen…** installiert eine neue Version. Der Server hält dafür
  einige Sekunden an.

## Ihr Konto {#your-account}

Das Konto ist nach Ihrem Mac-Benutzer benannt, etwa `sasha@lemmary.local`, mit
einem zufälligen Passwort in Ihrem Anmelde-Schlüsselbund: Öffnen Sie die
**Schlüsselbundverwaltung** und suchen Sie nach **Lemmary**. Sie brauchen es
nur, um sich auf einem anderen Gerät anzumelden oder es in Ihrem Profil zu
ändern. Danach meldet **Lemmary öffnen** Sie nicht mehr an, und Sie melden sich
selbst an.

Die App meldet Sie an, indem sie Ihre Sitzung im Link an den Browser übergibt;
der Server nimmt sie an, weil die App `AUTH_HANDOFF_ENABLED` setzt (siehe
[Konfiguration](/de/setup#environment-variables)), und nur, solange Ihr Konto
das einzige ist: Wer sonst ein Konto hat, könnte Ihnen einen solchen Link
schicken, der Sie in sein Konto anmeldet. Sobald es ein zweites Konto gibt, auf
welchem Weg auch immer es erreicht wird, zeigt **Lemmary öffnen** die
Anmeldeseite.

Ist **Andere Geräte im Netzwerk zulassen** eingeschaltet, setzt die App es
nicht, und **Lemmary öffnen** zeigt ebenfalls die Anmeldeseite. Um selbst zu
entscheiden, tragen Sie `AUTH_HANDOFF_ENABLED=1` oder `=0` in die `.env`
[unten](#configuration) ein; auch mit `=1` werden Sie nur angemeldet, solange
Ihr Konto das einzige ist.

## Importieren {#importing}

Neben dem Hochladen gibt es zwei Wege hinein, beide von Anfang an aktiv:

- **Der Importordner**, `~/Lemmary Import`, bis Sie mit **Ändern…** im Fenster
  einen anderen wählen, etwa den Ordner, in den Ihr Scanner bereits speichert.
  Eine dort abgelegte Datei wird innerhalb von fünf Minuten zum Dokument, und
  die Ordner, in denen sie liegt, werden zu ihren Tags. Dateien, die schon darin
  liegen, werden ebenfalls importiert: Ein Ordner mit Scans aus Jahren wird
  vollständig importiert, zu den Kosten ihrer Verarbeitung. Jede Datei wird
  einmal importiert und bleibt liegen, außer **Admin → Ingest** löscht sie nach
  dem Import. Siehe [Import-Ordner](/de/setup#ingest-folder).

  Bei einem Ordner in Dokumente, Schreibtisch, Downloads, iCloud Drive oder auf
  einem anderen Laufwerk fragt macOS einmal, ob Lemmary ihn lesen darf. Haben
  Sie abgelehnt, erlauben Sie es unter **Systemeinstellungen → Datenschutz &
  Sicherheit → Dateien und Ordner**.
- **Ein Postfach.** Geben Sie unter **Admin → Ingest** einen IMAP-Server,
  Benutzernamen und Passwort an, und die Anhänge neuer Mails werden zu
  Dokumenten. Siehe [Import per IMAP](/de/setup#ingest-from-imap). Das
  Passwort wird unverschlüsselt gespeichert, wie bei jeder Installation ohne
  [Verschlüsselung im Ruhezustand](/de/encryption).

## Wo Ihre Daten liegen {#where-your-data-is}

| Was | Wo |
| --- | --- |
| Datenbank, Dokumente, Suchindex | `~/Library/Application Support/Lemmary/pb_data` |
| Downloads von Lemmary Engine | `~/Library/Application Support/Lemmary/local_ai` |
| Server-Protokoll | `~/Library/Logs/Lemmary/lemmary.log` |

Für ein Backup beenden Sie Lemmary und kopieren `pb_data`, oder nutzen Time
Machine. Für einen Umzug zu Docker kopieren Sie `pb_data` in das Volume des
Containers (siehe [Self-Hosting](/de/self_hosting)).

## Konfiguration {#configuration}

Einstellungen liegen wie bei jeder Installation unter **Admin**. Der erste Start
schreibt eine `.env` in `~/Library/Application Support/Lemmary`, die das
Postfach, [verwandte Dokumente](/de/setup#related-documents)
und die [Erkennung von Beinahe-Duplikaten](/de/setup#duplicate-detection)
einschaltet. Bearbeiten Sie sie oder ergänzen Sie weitere
[Umgebungsvariablen](/de/setup#environment-variables), und wählen Sie dann
**Neu starten** im Fenster. Einige setzt die App selbst, und eine `.env` kann
sie nicht ändern: `INGEST_DIR`, den Importordner; `LOCAL_AI_DIR`;
`LOCAL_AI_IDLE_MINUTES=5`, damit der Embedder von
[Lemmary Engine](/de/local_ai) seinen Speicher freigibt, wenn er nicht gebraucht
wird; und `UPDATE_CHECK_ENABLED=0`, da sich die App selbst aktualisiert. Die
Ausnahme ist `AUTH_HANDOFF_ENABLED`: Die App setzt es so, wie
[Ihr Konto](#your-account) beschreibt, sofern die `.env` es nicht tut.

Der Port ist 8095. So ändern Sie ihn:

```bash
defaults write eu.buldezir.lemmary Port -int 8100
```

[Verschlüsselung im Ruhezustand](/de/encryption) ist nicht verfügbar: Sie
braucht ein speicherbasiertes Arbeitsverzeichnis, und das kann nur Linux
bestätigen.
