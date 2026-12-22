import type { Catalog } from '.'

export const de: Catalog = {
  'common.language': 'Sprache',
  'theme.label': 'Design',
  'theme.system': 'System',
  'theme.light': 'Hell',
  'theme.dark': 'Dunkel',
  'account.themeHint':
    'Wird nur in diesem Browser gespeichert. Anders als die Sprache folgt es Ihrem Konto nicht auf andere Geräte. System folgt der hellen oder dunklen Einstellung Ihres Geräts.',
  'footer.documentation': 'Dokumentation',
  'footer.github': 'GitHub-Repository',
  'common.save': 'Speichern',
  'common.saving': 'Wird gespeichert…',
  'common.cancel': 'Abbrechen',
  'common.close': 'Schließen',
  'common.delete': 'Löschen',
  'common.remove': 'Entfernen',
  'common.edit': 'Bearbeiten',
  'common.retry': 'Erneut versuchen',
  'common.loading': 'Wird geladen…',
  'common.untitledDocument': 'Unbenanntes Dokument',
  'common.documents': { one: '{count} Dokument', other: '{count} Dokumente' },

  'nav.badgeInbox': 'noch nicht fertig verarbeitet',
  'nav.badgeActivity': 'in Verarbeitung',
  'nav.documents': 'Dokumente',
  'nav.inbox': 'Posteingang',
  'nav.upload': 'Hochladen',
  'nav.activity': 'Aktivität',
  'nav.deepResearch': 'Deep Research',
  'nav.account': 'Konto',
  'nav.tags': 'Tags',
  'nav.fieldOptions': 'Feldoptionen',
  'nav.rules': 'Regeln',
  'nav.bulkActions': 'Massenaktionen',
  'nav.ocrTest': 'OCR-Test',
  'nav.export': 'Export',
  'nav.import': 'Import',
  'nav.admin': 'Admin',
  'nav.database': 'Datenbank',

  'documentStatus.pending': 'Ausstehend',
  'documentStatus.processing': 'In Verarbeitung',
  'documentStatus.completed': 'Abgeschlossen',
  'documentStatus.failed': 'Fehlgeschlagen',
  'documentStatus.cancelled': 'Abgebrochen',
  'documentStatus.needsReview': 'Prüfung nötig',
  'documentStatus.passwordRequired': 'Passwort erforderlich',

  'processing.stepUnlock': 'Passwortprüfung',
  'processing.stepPreview': 'Vorschau',
  'processing.stepDetectDuplicates': 'Duplikate erkennen',
  'processing.stepExtractMetadata': 'Metadaten extrahieren',
  'processing.stepApplyMetadata': 'Metadaten übernehmen',
  'processing.stepEmbed': 'Suchvektoren erstellen',
  'processing.descUnlock': 'Ein PDF, das ein Passwort braucht, anhalten, bevor etwas es liest',
  'processing.descPreview': 'Vorschaubild der ersten Seite neu erzeugen (nur PDF)',
  'processing.descOcr': 'Texterkennung auf der Originaldatei erneut ausführen',
  'processing.descDetectDuplicates':
    'OCR-Text auf Beinahe-Duplikate vergleichen (wenn in den Einstellungen aktiviert)',
  'processing.descExtractMetadata': 'KI-Metadatenextraktion aus dem OCR-Text erneut ausführen',
  'processing.descApplyMetadata': 'Extrahierte Metadaten in das Dokument schreiben',
  'processing.descEmbed':
    'Die Abschnittsvektoren neu erstellen, über die Deep Search nach Bedeutung sucht (wenn ein Embedding-Modell gesetzt ist)',
  'processing.stepLinkRelated': 'Verwandte Dokumente verknüpfen',
  'processing.descLinkRelated':
    'Dokumente mit gleicher Referenznummer oder, mit Embeddings, ähnlicher Bedeutung verknüpfen (wenn RELATED_LINKING_ENABLED gesetzt ist)',
  'processing.stepRunRules': 'Regeln ausführen',
  'processing.descRunRules': 'Ihre Regeln auf die neuen Metadaten des Dokuments anwenden',
  'processing.modeAuto': 'Automatisch (je Dokument)',
  'processing.modeFull': 'Vollständige Pipeline',
  'processing.modeExtraction': 'Nur Extraktion',
  'processing.durationMs': '{ms} ms',
  'processing.durationSeconds': '{seconds} s',
  'processing.durationMinutes': '{minutes} min {seconds} s',
  'processing.durationHours': '{hours} h {minutes} min',
  'processing.cancelled': 'Verarbeitung abgebrochen',
  'processing.retrying': '{step} wird erneut versucht (Versuch {attempt})',
  'processing.stepFailed': '{step} fehlgeschlagen',
  'processing.failed': 'Verarbeitung fehlgeschlagen',
  'processing.confirmReviewFailedOne':
    '{reason}. Trotzdem als geprüft markieren?\n\nEs bleibt, wie es ist, und die Suche findet es womöglich erst nach einer erneuten Verarbeitung.',
  'processing.confirmReviewFailedMany':
    'Bei {count} davon ist die Verarbeitung fehlgeschlagen. Trotzdem als geprüft markieren?\n\nSie bleiben, wie sie sind, und die Suche findet sie womöglich erst nach einer erneuten Verarbeitung.',
  'processing.notStarted': 'Noch nicht gestartet',
  'processing.notStartedHint':
    'Prüfen Sie, ob die OCR- und KI-Anbieter in den Einstellungen konfiguriert sind, und auf der Seite Aktivität, ob die Verarbeitung pausiert.',
  'processing.running': 'Verarbeitung läuft',
  'processing.runningFor': 'Verarbeitung läuft — {duration}',

  'researchSteps.searching': 'Suche läuft',
  'researchSteps.searchingQuery': 'Suche nach „{query}“',
  'researchSteps.readingDocuments': {
    one: '{count} Dokument wird gelesen',
    other: '{count} Dokumente werden gelesen',
  },
  'researchSteps.surveying': 'Dokumente werden gesichtet',
  'researchSteps.surveyingQuery': 'Dokumente werden auf „{query}“ gesichtet',
  'researchSteps.counting': 'Dokumente werden gezählt',
  'researchSteps.countingQuery': 'Dokumente zu „{query}“ werden gezählt',
  'researchSteps.searchingWeb': 'Websuche läuft',
  'researchSteps.searchingWebQuery': 'Websuche nach „{query}“',
  'researchSteps.readingPages': {
    one: '{count} Seite wird gelesen',
    other: '{count} Seiten werden gelesen',
  },
  'researchSteps.writing': 'Antwort wird geschrieben',
  'researchSteps.surveyedProgress': {
    one: '{done} von {count} Dokument gesichtet',
    other: '{done} von {count} Dokumenten gesichtet',
  },
  'researchSteps.found': { one: '{count} Dokument gefunden', other: '{count} Dokumente gefunden' },
  'researchSteps.queryOutcome': '„{query}“ — {outcome}',
  'researchSteps.andMore': ' und {count} weitere',
  'researchSteps.readTitles': 'Gelesen: {titles}',
  'researchSteps.summarisedTitles': 'Gelesen und zusammengefasst: {titles}',
  'researchSteps.readDocuments': 'Dokumente gelesen',
  'researchSteps.summarisedDocuments': 'Dokumente gelesen und zusammengefasst',
  'researchSteps.surveyed': { one: '{count} Dokument gesichtet', other: '{count} Dokumente gesichtet' },
  'researchSteps.surveyedQuery': {
    one: '{count} Dokument auf „{query}“ gesichtet',
    other: '{count} Dokumente auf „{query}“ gesichtet',
  },
  'researchSteps.counted': { one: '{count} Dokument gezählt', other: '{count} Dokumente gezählt' },
  'researchSteps.byType': 'nach Typ',
  'researchSteps.byCorrespondent': 'nach Korrespondent',
  'researchSteps.byYear': 'nach Jahr',
  'researchSteps.byMonth': 'nach Monat',
  'researchSteps.byTag': 'nach Tag',
  'researchSteps.countedQuery': {
    one: '{count} Dokument zu „{query}“ gezählt',
    other: '{count} Dokumente zu „{query}“ gezählt',
  },
  'researchSteps.results': { one: '{count} Ergebnis', other: '{count} Ergebnisse' },
  'researchSteps.searchedWeb': {
    one: 'Web durchsucht — {count} Ergebnis',
    other: 'Web durchsucht — {count} Ergebnisse',
  },
  'researchSteps.readWebPages': 'Webseiten gelesen',
  'researchSteps.answerWritten': 'Antwort geschrieben',
  'researchSteps.charted': 'Diagramm „{title}“ erstellt',
  'researchSteps.wroteReport': 'Bericht „{title}“ geschrieben',

  'contextUsage.tokens': '{used} Tokens',
  'contextUsage.tokensOfWindow': '{used} / {window} Tokens ({percent} %)',
  'contextUsage.overflow':
    'Diese Frage umfasst etwa {asked} Tokens; zusammen mit dem bisherigen Chat sind das rund {total} – mehr als die {budget}, die dieses Modell aufnehmen kann, wenn noch Platz für eine Antwort bleiben soll.',

  'apiClient.connectionLost':
    'Der Server ist nicht erreichbar. Prüfen Sie Ihre Verbindung und versuchen Sie es erneut.',
  'apiClient.streamConnectionLost':
    'Die Verbindung zum Server wurde unterbrochen. Der Lauf geht weiter, und seine Antwort erscheint in Ihrem Chatverlauf.',
  'apiClient.jobLabel': 'Auftrag',
  'apiClient.pollFailed': 'Status des Vorgangs „{label}“ konnte nicht abgefragt werden',
  'apiClient.noResult': 'Vorgang „{label}“ wurde ohne Ergebnis abgeschlossen',
  'apiClient.jobFailed': 'Vorgang „{label}“ ist fehlgeschlagen',
  'apiClient.timedOut':
    'Vorgang „{label}“ dauert länger als erwartet; er läuft möglicherweise noch auf dem Server',

  'webauthn.unreadableChallenge':
    'Der Server hat eine Passkey-Challenge gesendet, die dieser Browser nicht lesen konnte.',
  'webauthn.unreadableRequest': 'Der Server hat eine unlesbare Passkey-Anfrage gesendet.',
  'webauthn.noChallenge': 'Der Server hat eine Passkey-Anfrage ohne Challenge gesendet.',
  'webauthn.noCredentialId': 'Der Server hat ein Passkey-Credential ohne ID gesendet.',
  'webauthn.noUserHandle': 'Der Server hat eine Passkey-Anfrage ohne User-Handle gesendet.',
  'webauthn.unreadablePasskey': 'Der Authenticator hat einen unlesbaren Passkey zurückgegeben.',
  'webauthn.unsupportedBrowser': 'Dieser Browser unterstützt keine Passkeys.',
  'webauthn.insecureContext':
    'Passkeys erfordern eine sichere Verbindung. Öffnen Sie diese App über HTTPS oder über localhost.',
  'webauthn.ipAddress':
    'Passkeys funktionieren nicht mit einer IP-Adresse. Öffnen Sie diese App über ihren Hostnamen (zum Beispiel http://localhost:8090 oder https://archive.example.com).',
  'webauthn.setupCancelled':
    'Die Passkey-Einrichtung wurde abgebrochen oder ist abgelaufen. Es wurde nichts gespeichert.',
  'webauthn.signInCancelledOrTimedOut':
    'Die Passkey-Anmeldung wurde abgebrochen oder ist abgelaufen. Versuchen Sie es erneut oder melden Sie sich mit E-Mail und Passwort an.',
  'webauthn.signInCancelled': 'Die Passkey-Anmeldung wurde abgebrochen.',
  'webauthn.alreadyRegistered':
    'Dieses Gerät hat bereits einen Passkey für dieses Konto. Melden Sie sich damit an oder entfernen Sie zuerst den alten.',
  'webauthn.securityError':
    'Passkeys erfordern eine sichere Verbindung zu einem Hostnamen. Eine reine HTTP-Seite oder eine Adresse wie http://192.168.1.10 kann sie nicht nutzen.',
  'webauthn.notSupported': 'Dieses Gerät konnte keinen Passkey eines unterstützten Typs erstellen.',
  'webauthn.constraint':
    'Dieses Gerät kann noch keinen Passkey erstellen – möglicherweise muss zuerst eine Bildschirmsperre oder Biometrie eingerichtet werden.',
  'webauthn.unknownError':
    'Der Authenticator konnte die Anfrage nicht abschließen. Versuchen Sie es erneut.',
  'webauthn.staleCredential':
    'Dieser Passkey ist auf diesem Server nicht mehr gültig. Melden Sie sich auf andere Weise an, entfernen Sie ihn und fügen Sie ihn erneut hinzu.',
  'webauthn.setupFailed': 'Passkey-Einrichtung fehlgeschlagen',
  'webauthn.signInFailed': 'Passkey-Anmeldung fehlgeschlagen',
  'webauthn.defaultName': 'Passkey',
  'webauthn.browserOnPlatform': '{browser} auf {platform}',

  'auth.required': 'Anmeldung erforderlich',
  'auth.signInCancelled': 'Die Anmeldung wurde abgebrochen.',
  'auth.oauthNewAccount':
    'Authentifizierung fehlgeschlagen. Ist dieses Konto neu, muss ein Admin zuerst einen Benutzer mit derselben E-Mail-Adresse anlegen.',
  'auth.signInFailed': 'Anmeldung fehlgeschlagen',
  'auth.pairedUserFailed': 'Das verknüpfte Benutzerkonto konnte nicht erstellt werden',
  'auth.passkeyStartFailed': 'Passkey-Anmeldung konnte nicht gestartet werden',
  'auth.noPasskeySelected': 'Es wurde kein Passkey ausgewählt.',
  'auth.accountInfoFailed': 'Kontoinformationen konnten nicht geladen werden',

  'mcpSnippets.terminal': 'Terminal',
  'mcpSnippets.terminalCodex': 'Terminal (den export-Befehl in Ihrem Shell-Profil behalten)',

  'providers.sdkChatgpt': 'ChatGPT-Abo',
  'providers.sdkLocal': 'Lokale Embeddings',
  'providers.sdkDocling': 'Lokale OCR',
  'providers.aliasLocal': 'Lokale Embeddings',
  'providers.localOcrModelHint':
    'Optional. Benennt die OCR-Engine von Docling – rapidocr (Standard, die PP-OCR-Modelle von PaddleOCR), easyocr, tesserocr oder tesseract. Ein unbekannter Name wird stillschweigend ignoriert, prüfen Sie also die Schreibweise.',
  'providers.keylessHint':
    'Läuft auf Ihrem eigenen Host, daher ist kein API-Schlüssel nötig – die Adresse ist die ganze Konfiguration.',
  'providers.docsGoogleVision': 'Google-Vision-API-Schlüssel',
  'providers.docsChatgpt': 'ChatGPT-Anmeldung',
  'providers.docsGuidedSetup': 'geführte Einrichtung von KI-Anbietern',
  'providers.docsWebSearch': 'Websuche-Anbieter',
  'providers.docsAiProviders': 'KI-Anbieter',
  'providers.ocrModelWarning':
    'Wählen Sie dieses Modell mit Bedacht – dieser Anbieter gibt nicht an, welche Modelle Dateieingaben akzeptieren.',
  'providers.unboundModel': 'nicht konfiguriert',
  'providers.loadFailed': 'Anbieter konnten nicht geladen werden',
  'providers.createFailed': 'Anbieter konnte nicht angelegt werden',
  'providers.updateFailed': 'Anbieter konnte nicht aktualisiert werden',
  'providers.deleteFailed': 'Anbieter konnte nicht gelöscht werden',
  'providers.modelsFailed': 'Modelle konnten nicht geladen werden',
  'providers.chatgptStartFailed': 'ChatGPT-Anmeldung konnte nicht gestartet werden',
  'providers.chatgptCheckFailed': 'ChatGPT-Anmeldung konnte nicht geprüft werden',
  'providers.chatgptSignOutFailed': 'Abmeldung von ChatGPT fehlgeschlagen',
  'providers.ocrProvidersFailed': 'OCR-Anbieter konnten nicht geladen werden',
  'providers.ocrTestFailed': 'OCR-Test fehlgeschlagen',

  'limits.loadFailed': 'Instanzlimits konnten nicht geladen werden',
  'limits.documents': 'Dokumente',
  'limits.pages': 'Seiten',
  'limits.storage': 'Speicher',
  'limits.additionalUsers': 'Weitere Benutzer',

  'imports.startFailed': 'Import konnte nicht gestartet werden',
  'imports.missingJobId': 'Import-Job-ID fehlt in der Serverantwort',
  'imports.readFailed': 'Das Archiv konnte nicht gelesen werden',
  'imports.discardFailed': 'Das Archiv konnte nicht verworfen werden',
  'imports.jobLabel': 'Import',

  'meta.loadFailed': 'App-Metadaten konnten nicht geladen werden',
  'meta.setupStatusFailed': 'Einrichtungsstatus konnte nicht geladen werden',
  'meta.createAdminFailed': 'Admin-Konto konnte nicht erstellt werden',

  'scan.discoverFailed': 'Die Suche nach Scannern ist fehlgeschlagen',
  'scan.startFailed': 'Der Scan konnte nicht gestartet werden',
  'scan.missingJobId': 'Scan-Job-ID fehlt in der Serverantwort',
  'scan.jobLabel': 'Scan',
  'scan.discardFailed': 'Der Scan konnte nicht verworfen werden',
  'scan.saveFailed': 'Der Scan konnte nicht gespeichert werden',
  'scan.loadFailed': 'Der Scan konnte nicht geladen werden',
  'scan.pages': { one: '{count} Seite', other: '{count} Seiten' },

  'split.readFailed': 'Das PDF konnte nicht gelesen werden',
  'split.discardFailed': 'Das PDF konnte nicht verworfen werden',
  'split.pageFailed': 'Seite {page} konnte nicht geladen werden',
  'split.detectStartFailed': 'Die Erkennung konnte nicht gestartet werden',
  'split.detectMissingJobId': 'Erkennungs-Job-ID fehlt in der Serverantwort',
  'split.detectLabel': 'Erkennung',
  'split.startFailed': 'Die Aufteilung konnte nicht gestartet werden',
  'split.missingJobId': 'Aufteilungs-Job-ID fehlt in der Serverantwort',
  'split.jobLabel': 'Aufteilung',

  'maintenanceApi.duplicateScanFailed': 'Duplikatsuche fehlgeschlagen',
  'maintenanceApi.mailboxScanFailed': 'Postfach-Scan fehlgeschlagen',
  'maintenanceApi.mailboxScanLoadFailed': 'Postfach-Scan konnte nicht geladen werden',
  'maintenanceApi.reindexFailed': 'Neuindizierung der Suche fehlgeschlagen',
  'maintenanceApi.backfillFailed': 'Nachberechnung der Embeddings fehlgeschlagen',
  'maintenanceApi.backfillLoadFailed': 'Status der Embedding-Nachberechnung konnte nicht geladen werden',
  'maintenanceApi.pruneFailed': 'Bereinigung veralteter Daten fehlgeschlagen',
  'maintenanceApi.stopQueueFailed': 'Die Warteschlange konnte nicht angehalten werden',
  'maintenanceApi.queueHoldFailed': 'Der Status der Warteschlange konnte nicht geladen werden',
  'maintenanceApi.discardFailed': 'Die unverarbeiteten Dokumente konnten nicht gelöscht werden',

  'ai.responseFailed': 'KI-Antwort konnte nicht abgerufen werden',
  'ai.emptyResponse': 'Die KI-Antwort war leer',
  'ai.researchFailed': 'Die Recherche in Ihrem Archiv ist fehlgeschlagen',
  'ai.searchFailed': 'Die Suche in Ihrem Archiv ist fehlgeschlagen',
  'ai.cancelFailed': 'Der Lauf konnte nicht abgebrochen werden',

  'tagsApi.signedInRequired': 'Sie müssen angemeldet sein, um einen Tag anzulegen.',
  'tagsApi.assignFailed': 'Tags konnten nicht zugewiesen werden.',
  'tagsApi.assignPartial': '{done} getaggt; {failed} fehlgeschlagen.',
  'tagsApi.removeFailed': 'Tags konnten nicht entfernt werden.',
  'tagsApi.removePartial': 'Bei {done} Tags entfernt; {failed} fehlgeschlagen.',
  'tagsApi.countFailed': 'Dokumente konnten nicht gezählt werden',
  'tagsApi.assignStartFailed': 'Die Tag-Zuweisung konnte nicht gestartet werden',
  'tagsApi.assignMissingJobId': 'Job-ID der Tag-Zuweisung fehlt in der Serverantwort',
  'tagsApi.jobLabel': 'Tag-Zuweisung',
  'tagsApi.duplicateName': 'Sie haben bereits einen Tag namens „{name}“.',
  'tagsApi.saveFailed': 'Der Tag konnte nicht gespeichert werden.',

  'users.loadFailed': 'Benutzer konnten nicht geladen werden',
  'users.createFailed': 'Der Benutzer konnte nicht angelegt werden',
  'users.updateFailed': 'Der Benutzer konnte nicht aktualisiert werden',
  'users.deleteFailed': 'Der Benutzer konnte nicht gelöscht werden',

  'chats.loadListFailed': 'Chats konnten nicht geladen werden',
  'chats.loadFailed': 'Der Chat konnte nicht geladen werden',
  'chats.renameFailed': 'Der Chat konnte nicht umbenannt werden',
  'chats.forkFailed': 'Der Chat konnte nicht abgezweigt werden',
  'chats.deleteFailed': 'Der Chat konnte nicht gelöscht werden',
  'chats.reportFailed': 'Der Bericht konnte nicht heruntergeladen werden',
  'chats.newChat': 'Neuer Chat',

  'passkeys.loadFailed': 'Passkeys konnten nicht geladen werden',
  'passkeys.renameFailed': 'Der Passkey konnte nicht umbenannt werden',
  'passkeys.removeFailed': 'Der Passkey konnte nicht entfernt werden',
  'passkeys.setupStartFailed': 'Die Passkey-Einrichtung konnte nicht gestartet werden',
  'passkeys.noneCreated': 'Es wurde kein Passkey erstellt.',
  'passkeys.saveFailed': 'Der Passkey konnte nicht gespeichert werden',
  'passkeys.never': 'Nie',

  'settingsApi.statsFailed': 'Embedding-Statistik konnte nicht geladen werden',
  'settingsApi.loadFailed': 'Einstellungen konnten nicht geladen werden',
  'settingsApi.saveFailed': 'Einstellungen konnten nicht gespeichert werden',
  'customFieldsApi.duplicateName': 'Ein eigenes Feld namens „{name}“ gibt es bereits.',
  'customFieldsApi.duplicateChoice': 'Die Auswahl „{name}“ steht doppelt in der Liste.',
  'customFieldsApi.saveFailed': 'Das eigene Feld konnte nicht gespeichert werden.',

  'mcp.statusFailed': 'Der MCP-Endpunkt konnte nicht geprüft werden',
  'tokens.loadFailed': 'Tokens konnten nicht geladen werden',
  'tokens.revokeFailed': 'Das Token konnte nicht widerrufen werden',

  'documents.noFile': 'Dieses Dokument hat keine Datei.',
  'documents.largeFile':
    'Über {size}. Bei großen Dateien kann OCR fehlschlagen oder die Verarbeitung deutlich länger dauern.',
  'documents.tooLarge':
    'Diese Datei ist {size} groß und überschreitet das Limit von {limit} für ein einzelnes Dokument.',
  'documents.uploadFailed': 'Hochladen fehlgeschlagen',
  'documents.deleteFailed': 'Löschen nicht möglich.',
  'documents.deletePartial': '{done} gelöscht; {failed} fehlgeschlagen.',
  'documents.markReviewedFailed': 'Konnte nicht als geprüft markiert werden.',
  'documents.markReviewedPartial': '{done} als geprüft markiert; {failed} fehlgeschlagen.',
  'documents.markUnreviewedFailed': 'Konnte nicht als ungeprüft markiert werden.',
  'documents.markUnreviewedPartial': '{done} als ungeprüft markiert; {failed} fehlgeschlagen.',
  'documents.setFieldFailed': 'Feld konnte nicht gesetzt werden.',
  'documents.setFieldPartial': '{done} aktualisiert; {failed} fehlgeschlagen.',
  'documents.providerDefault': 'Anbieter-Standard',
  'documents.reprocessAllFailed': 'Alle fehlgeschlagenen erneut verarbeiten ({count})',
  'documents.reprocessFailed': 'Erneute Verarbeitung fehlgeschlagen',
  'documents.searchFailed': 'Dokumentsuche fehlgeschlagen',
  'documents.tooManyMatches':
    'Die Filter treffen auf mehr als {count} Dokumente zu. Schränken Sie sie ein.',
  'documents.timelineFailed': 'Die Zeitleiste konnte nicht geladen werden',
  'documents.signedInRequired': 'Sie müssen angemeldet sein, um Metadaten zu speichern.',
  'documents.translationFailed': 'Übersetzung fehlgeschlagen',
  'documents.downloadArchiveFailed': 'Archiv konnte nicht heruntergeladen werden',

  'shares.failed': 'Teilen nicht möglich.',
  'shares.partial': '{done} geteilt; {failed} fehlgeschlagen.',

  'useAsync.loadFailed': 'Laden fehlgeschlagen',

  'useSettingsForm.saved': 'Einstellungen gespeichert.',
  'useSettingsForm.leaveConfirm':
    'Ohne Speichern verlassen? Die Änderungen auf diesem Tab gehen verloren.',

  'useChatSession.runEndedWithoutAnswer': 'Dieser Lauf endete ohne Antwort.',
  'useChatSession.followFailed': 'Dem laufenden Chat konnte nicht gefolgt werden',

  'useChatWorkspace.researchNoAnswer': 'Die Recherche endete ohne Antwort.',
  'useChatWorkspace.searchNoAnswer': 'Die Suche endete ohne Antwort.',
  'useChatWorkspace.confirmDelete': '„{title}“ löschen? Dies kann nicht rückgängig gemacht werden.',
  'useChatWorkspace.interrupted':
    'Die Verbindung wurde unterbrochen, und der Lauf endete ohne Antwort. Versuchen Sie es erneut.',
  'useChatWorkspace.researchCancelled': 'Recherche abgebrochen.',
  'useChatWorkspace.searchCancelled': 'Suche abgebrochen.',

  'useDocumentList.loadFailed': 'Dokumente konnten nicht geladen werden',
  'useDocumentList.confirmReprocessOne': 'Dieses Dokument erneut verarbeiten?',
  'useDocumentList.confirmReprocessMany': {
    one: 'Diese {count} Dokumente erneut verarbeiten?',
    other: 'Diese {count} Dokumente erneut verarbeiten?',
  },
  'useDocumentList.steps': 'Schritte: {mode}',
  'useDocumentList.models': 'Modelle: {models}',
  'useDocumentList.overwriteWarning': 'Vorhandene Metadaten können überschrieben werden.',
  'useDocumentList.queuedSkipped':
    '{queued} eingereiht, {skipped} übersprungen, da bereits in der Warteschlange.',
  'useDocumentList.queued': '{queued} zur erneuten Verarbeitung eingereiht.',
  'useDocumentList.tagAdded': 'Tag „{name}“ hinzugefügt.',
  'useDocumentList.addTagFailed': 'Der Tag konnte nicht hinzugefügt werden',
  'useDocumentList.markedReviewedOne': 'Als geprüft markiert.',
  'useDocumentList.markedReviewedMany': '{count} als geprüft markiert.',
  'useDocumentList.markReviewedFailed': 'Konnte nicht als geprüft markiert werden',
  'useDocumentList.nothingReviewable':
    'Keines davon kann als geprüft markiert werden: Sie warten noch, werden verarbeitet oder wurden abgebrochen.',
  'useDocumentList.reviewSkipped':
    '{count} übersprungen: wartend, in Verarbeitung oder abgebrochen.',
  'useDocumentList.confirmDeleteOne': 'Dieses Dokument löschen?',
  'useDocumentList.confirmDeleteMany': {
    one: 'Diese {count} Dokumente löschen?',
    other: 'Diese {count} Dokumente löschen?',
  },
  'useDocumentList.deleteWarning':
    'Dadurch werden die Dokumente und ihre Dateien endgültig entfernt. Dies kann nicht rückgängig gemacht werden.',
  'useDocumentList.deletedOne': 'Gelöscht.',
  'useDocumentList.deletedMany': { one: '{count} Dokumente gelöscht.', other: '{count} Dokumente gelöscht.' },
  'useDocumentList.deleteFailed': 'Löschen nicht möglich',

  'settingsFeedback.saving': 'Wird gespeichert...',
  'settingsFeedback.save': 'Einstellungen speichern',
  'settingsFeedback.unsaved': 'Nicht gespeicherte Änderungen',
  'settingsFeedback.loading': 'Einstellungen werden geladen...',
  'settingsFeedback.managedByHost':
    'Dies wird von Ihrem Hosting-Anbieter verwaltet und ist hier nicht verfügbar.',

  'suggestedTags.suggested': 'Vorgeschlagen',
  'suggestedTags.add': 'Tag {name} hinzufügen',
  'suggestedTags.addTitle': 'Diesen Tag anlegen und dem Dokument hinzufügen',

  'webSearchToggle.label': 'Im Web suchen',
  'webSearchToggle.hint':
    'Sucht online, wenn Ihr Archiv die Frage nicht beantworten kann. Kostet ein Websuche-Guthaben pro Abfrage. Gilt nur für diese Frage — die nächste beginnt wieder ohne.',

  'tagFilter.noTags': 'Ohne Tags',
  'tagFilter.unknownTag': 'Unbekannter Tag',
  'tagFilter.remove': '{name} entfernen',
  'tagFilter.orPick': 'Oder einen Tag wählen...',
  'tagFilter.addTag': 'Tag hinzufügen...',
  'tagFilter.allTags': 'Alle Tags',
  'tagFilter.label': 'Nach Tag filtern',

  'pagination.showing': '{start}–{end} von {total}',
  'pagination.label': 'Seitennavigation',
  'pagination.previous': 'Zurück',
  'pagination.next': 'Weiter',
  'pagination.perPage': 'Pro Seite',

  'limitsUsage.usedOf': '{used} von {limit}',

  'chatWorkspaceFrame.hint': '{hint} Chats werden gespeichert.',
  'chatWorkspaceFrame.chats': 'Chats ({count})',

  'documentPreview.loadFailed': 'Die Datei konnte nicht geladen werden',
  'documentPreview.noPreview': 'Für diesen Dateityp gibt es keine Vorschau.',
  'documentPreview.loading': 'Vorschau wird geladen...',
  'documentPreview.label': 'Dokumentvorschau',
  'documentPreview.imageFailed': 'Das Bild konnte nicht geladen werden.',

  'chatComposer.ctrlEnter': 'Strg + Enter',
  'chatComposer.attach': 'Dokument anhängen',
  'chatComposer.attached': 'Angehängte Dokumente',
  'chatComposer.detach': '{title} entfernen',

  'chatTranscript.label': 'Chatverlauf',
  'chatTranscript.loading': 'Chat wird geladen...',
  'chart.showData': 'Daten anzeigen',
  'chart.value': 'Wert',
  'chart.drawing': 'Diagramm: {title}',

  'documentBulkBar.hintReprocess':
    'Wählen Sie fehlgeschlagene oder abgebrochene Dokumente zum erneuten Verarbeiten aus.',
  'documentBulkBar.hintReview': 'Wählen Sie Dokumente aus, die als geprüft markiert werden sollen.',
  'documentBulkBar.hintReviewOrDelete':
    'Wählen Sie Dokumente aus, um sie als geprüft zu markieren oder zu löschen.',
  'documentBulkBar.selected': '{count} ausgewählt',
  'documentBulkBar.reprocessSteps': 'Schritte für die erneute Verarbeitung',
  'documentBulkBar.queueing': 'Wird eingereiht...',
  'documentBulkBar.reprocess': 'Erneut verarbeiten',
  'documentBulkBar.deleteSelected': 'Auswahl löschen',
  'documentBulkBar.selectAll': 'Alle auf der Seite auswählen',
  'documentBulkBar.clear': 'Auswahl aufheben',

  'documentCard.noSummary': 'Noch keine Zusammenfassung.',
  'documentCard.anotherDocument': 'einem anderen Dokument',
  'documentCard.possibleDuplicate': 'Mögliches Duplikat von {link}.',
  'documentCard.lowConfidence': 'Geringe Extraktionssicherheit ({pct} %).',
  'documentCard.waitingForReview': 'Wartet auf Prüfung.',
  'documentCard.select': '{title} auswählen',
  'documentCard.unknownType': 'Unbekannter Typ',
  'documentCard.filterBy': 'Nach {name} filtern',
  'documentCard.marking': 'Wird markiert...',
  'documentCard.markReviewed': 'Als geprüft markieren',

  'bulkDocumentCard.openNamed': '{title} in neuem Tab öffnen',
  'bulkDocumentCard.open': 'In neuem Tab öffnen',

  'processingSteps.none': 'Es wurden noch keine Schritte ausgeführt.',
  'processingSteps.skipped': 'übersprungen',
  'processingSteps.attempt': 'Versuch {count}',
  'processingSteps.steps': { one: '{count} Schritt', other: '{count} Schritte' },

  'documentFilters.searchPlaceholder': 'Titel, Tags, Zusammenfassung durchsuchen...',
  'documentFilters.tooShort': {
    one: 'Geben Sie mindestens {count} Zeichen ein, um zu suchen.',
    other: 'Geben Sie mindestens {count} Zeichen ein, um zu suchen.',
  },
  'documentFilters.allStatuses': 'Alle Status',
  'documentFilters.status': 'Verarbeitungsstatus',
  'documentFilters.from': 'Von Datum',
  'documentFilters.to': 'Bis Datum',
  'documentFilters.owner': 'Eigentümer',
  'documentFilters.mine': 'Nur meine',
  'documentFilters.shared': 'Nur geteilte',
  'documentFilters.allOwners': 'Alle Eigentümer',
  'documentFilters.sort': 'Sortierung',
  'documentFilters.sortAddedDesc': 'Zuletzt hinzugefügt',
  'documentFilters.sortAddedAsc': 'Zuerst hinzugefügt',
  'documentFilters.sortDateDesc': 'Neuestes Dokumentdatum',
  'documentFilters.sortDateAsc': 'Ältestes Dokumentdatum',
  'documentFilters.sortTitleAsc': 'Titel A–Z',
  'documentFilters.sortTitleDesc': 'Titel Z–A',
  'documentFilters.sortRelevance': 'Relevanz',
  'documentFilters.type': 'Dokumenttyp',
  'documentFilters.allTypes': 'Alle Typen',
  'documentFilters.correspondent': 'Korrespondent',
  'documentFilters.allCorrespondents': 'Alle Korrespondenten',
  'documentFilters.toggle': 'Filter',
  'documentFilters.toggleCount': 'Filter ({count})',

  'chatGPTSignIn.expired': 'Der Code ist abgelaufen. Starten Sie neu, um einen neuen zu erhalten.',
  'chatGPTSignIn.failed': 'ChatGPT-Anmeldung fehlgeschlagen',
  'chatGPTSignIn.startFailed': 'Die ChatGPT-Anmeldung konnte nicht gestartet werden',
  'chatGPTSignIn.signOutFailed': 'Abmelden fehlgeschlagen',
  'chatGPTSignIn.signedIn': 'Angemeldet.',
  'chatGPTSignIn.signedInAs': 'Angemeldet als {account}.',
  'chatGPTSignIn.signedInPlan': 'Angemeldet ({plan}).',
  'chatGPTSignIn.signedInAsPlan': 'Angemeldet als {account} ({plan}).',
  'chatGPTSignIn.signOut': 'Abmelden',
  'chatGPTSignIn.openAndEnter': 'Öffnen Sie {link} und geben Sie diesen Code ein:',
  'chatGPTSignIn.waiting':
    'Warten auf Ihre Bestätigung. Der Code ist etwa fünfzehn Minuten lang gültig.',
  'chatGPTSignIn.starting': 'Wird gestartet…',
  'chatGPTSignIn.signIn': 'Mit ChatGPT anmelden',
  'chatGPTSignIn.needsDeviceCode':
    'Erfordert, dass die Anmeldung per Gerätecode im Konto aktiviert ist, unter ChatGPT-Einstellungen → Sicherheit.',

  'documentTimeline.show': 'Zeitleiste anzeigen',
  'documentTimeline.hide': 'Zeitleiste ausblenden',
  'documentTimeline.title': 'Zeitleiste',
  'documentTimeline.noDate': 'Ohne Datum',

  'shareDialog.anUnknownAccount': 'einem unbekannten Konto',
  'shareDialog.sharedWithYouBy': 'Mit Ihnen geteilt von {name}',
  'shareDialog.sharedWith': 'Geteilt mit {names}',
  'shareDialog.loadFailed': 'Freigaben konnten nicht geladen werden.',
  'shareDialog.changeFailed': 'Freigabe konnte nicht geändert werden.',
  'shareDialog.title': 'Teilen',
  'shareDialog.description':
    'Jeder, den Sie hinzufügen, kann dieses Dokument lesen und seine Datei öffnen. Ändern oder löschen kann er es nicht.',
  'shareDialog.loading': 'Konten werden geladen...',
  'shareDialog.addAccount': 'Konto hinzufügen...',
  'shareDialog.noOtherAccounts': 'Keine weiteren Konten',
  'shareDialog.shareWith': 'Teilen mit',
  'shareDialog.notShared': 'Mit niemandem geteilt.',
  'shareDialog.unknownAccount': 'Unbekanntes Konto',
  'shareDialog.done': 'Fertig',

  'providerModelFields.none': 'Keiner',
  'providerModelFields.customModel': 'Eigene Modell-ID…',
  'providerModelFields.modelLabel': 'Modell für {label}',
  'providerModelFields.selectModel': 'Modell wählen',
  'providerModelFields.loadingModels': 'Modelle werden geladen…',
  'providerModelFields.modelId': 'Modell-ID',
  'providerModelFields.customModelLabel': 'Eigenes Modell für {label}',
  'providerModelFields.providerLabel': 'Anbieter für {label}',
  'providerModelFields.selectProvider': 'Anbieter wählen',
  'providerModelFields.modelsError': '{error}. Sie können trotzdem eine Modell-ID eingeben.',

  'bindingOverride.model': 'Modell für {label}: {model}',
  'bindingOverride.modelFromSettings': 'Modell für {label}: {model} (aus den Einstellungen)',
  'bindingOverride.modelFromProviderSettings':
    'Modell für {label}: {model} ({provider}, aus den Einstellungen)',
  'bindingOverride.useDifferent': 'Anderes Modell für {label} verwenden',
  'bindingOverride.noProvider':
    'Kein konfigurierter Anbieter kann diese Zuordnung bedienen. Fügen Sie einen in den Einstellungen hinzu.',
  'bindingOverride.extraction': 'Extraktion',
  'bindingOverride.embedding': 'Embedding',
  'bindingOverride.ocrHelp': 'Liest den Text aus dem Dokument.',
  'bindingOverride.extractionHelp':
    'Macht aus dem Text des Dokuments Titel, Datum, Typ und Tags.',
  'bindingOverride.embeddingHelp':
    'Erzeugt die Vektoren für die Suche. Muss das Modell nennen, das bereits in den Einstellungen hinterlegt ist — Vektoren eines anderen Modells werden geschrieben, aber nie gelesen, weil der Suchindex nur das konfigurierte liest.',

  'zipImportPanel.amazonHeading': 'Amazon-Bestellungen importieren',
  'zipImportPanel.amazonDescription':
    'Importieren Sie ein Archiv Ihres Amazon-Bestellverlaufs. Fordern Sie es bei Amazon unter Konto → Meine Daten anfordern → Ihre Bestellungen an; Amazon schickt einen Download-Link per E-Mail, sobald der Export bereit ist. Importiert werden nur die Rechnungs-PDFs — die CSV-Berichte und Zustellfotos im Archiv werden ignoriert.',
  'zipImportPanel.amazonChoose': 'Bestellexport auswählen (.zip)',
  'zipImportPanel.amazonFallback': 'Bestellexport',
  'zipImportPanel.amazonFound': {
    one: '{count} PDF-Datei gefunden',
    other: '{count} PDF-Dateien gefunden',
  },
  'zipImportPanel.amazonAllDuplicates':
    'Jede PDF-Datei in diesem Archiv ist bereits in Ihrer Bibliothek.',
  'zipImportPanel.zipHeading': 'ZIP-Archiv importieren',
  'zipImportPanel.zipDescription':
    'Importieren Sie ein selbst gepacktes ZIP mit Dokumenten — PDF, JPEG, PNG, WebP, Klartext, CSV, Word (.docx) oder Excel (.xlsx). Ordner im Archiv bleiben als Namenspräfix erhalten, alles andere darin wird ignoriert. Um stattdessen ein Lemmary-Backup wiederherzustellen, verwenden Sie {link}.',
  'zipImportPanel.zipLink': 'Archiv importieren',
  'zipImportPanel.zipChoose': 'ZIP-Archiv auswählen',
  'zipImportPanel.zipFallback': 'Archiv',
  'zipImportPanel.zipFound': { one: '{count} Datei gefunden', other: '{count} Dateien gefunden' },
  'zipImportPanel.zipAllDuplicates': 'Jede Datei in diesem Archiv ist bereits in Ihrer Bibliothek.',
  'zipImportPanel.readFailed': 'Das Archiv konnte nicht gelesen werden',
  'zipImportPanel.importFailed': 'Import fehlgeschlagen',
  'zipImportPanel.reading': 'Archiv wird gelesen…',
  'zipImportPanel.nothingYet': 'Noch wird nichts importiert',
  'zipImportPanel.new': { one: '{count} neu', other: '{count} neu' },
  'zipImportPanel.duplicates': '{count} bereits in Ihrer Bibliothek',
  'zipImportPanel.oversized': { one: '{count} zu groß', other: '{count} zu groß' },
  'zipImportPanel.ignored': {
    one: '{count} weitere Datei im Archiv ignoriert.',
    other: '{count} weitere Dateien im Archiv ignoriert.',
  },
  'zipImportPanel.tooLarge': 'Zu groß',
  'zipImportPanel.duplicate': 'Duplikat',
  'zipImportPanel.confirm': {
    one: 'Möchten Sie wirklich {count} Datei importieren (Duplikate werden ignoriert)?',
    other: 'Möchten Sie wirklich {count} Dateien importieren (Duplikate werden ignoriert)?',
  },
  'zipImportPanel.nothingImportable': 'Aus diesem Archiv kann nichts importiert werden.',
  'zipImportPanel.import': { one: '{count} Datei importieren', other: '{count} Dateien importieren' },
  'zipImportPanel.importing': '{done} von {total} werden importiert…',
  'zipImportPanel.queued':
    'Importierte Dokumente sind für OCR und KI-Verarbeitung eingereiht.',
  'zipImportPanel.imported': {
    one: '{count} Dokument importiert.',
    other: '{count} Dokumente importiert.',
  },
  'zipImportPanel.skippedDuplicates': {
    one: '{count} Duplikat ignoriert.',
    other: '{count} Duplikate ignoriert.',
  },
  'zipImportPanel.skippedOversized': {
    one: '{count} Datei als zu groß übersprungen.',
    other: '{count} Dateien als zu groß übersprungen.',
  },
  'zipImportPanel.failed': {
    one: '{count} Datei fehlgeschlagen.',
    other: '{count} Dateien fehlgeschlagen.',
  },
  'zipImportPanel.openInbox': 'Posteingang öffnen',
  'zipImportPanel.openDocuments': 'Dokumente öffnen',

  'loginPage.or': 'oder',
  'loginPage.loginFailed': 'Anmeldung fehlgeschlagen',
  'loginPage.passkeyFailed': 'Anmeldung mit Passkey fehlgeschlagen',
  'loginPage.signInFailed': 'Anmeldung fehlgeschlagen',
  'loginPage.tagline': 'Persönliches Dokumentenarchiv',
  'loginPage.email': 'E-Mail',
  'loginPage.password': 'Passwort',
  'loginPage.signingIn': 'Anmeldung läuft...',
  'loginPage.signIn': 'Anmelden',
  'loginPage.waitingPasskey': 'Warten auf Ihren Passkey...',
  'loginPage.passkey': 'Mit einem Passkey anmelden',
  'loginPage.signingInWith': 'Anmeldung mit {provider}...',
  'loginPage.continueWith': 'Weiter mit {provider}',

  'footer.feedback': 'Feedback',
  'rootLayout.help': 'Hilfe',
  'feedback.title': 'Feedback senden',
  'feedback.description': 'Melden Sie einen Fehler oder schlagen Sie eine Idee vor. Das geht an die Lemmary-Entwickler, nicht an den Admin dieser Instanz.',
  'feedback.kind': 'Art',
  'feedback.kind.bug': 'Fehler',
  'feedback.kind.idea': 'Idee',
  'feedback.kind.other': 'Sonstiges',
  'feedback.message': 'Nachricht',
  'feedback.email': 'E-Mail für Antwort',
  'feedback.emailHint': 'Optional, für eine Antwort.',
  'feedback.logs': 'Server-Logs',
  'feedback.logs.none': 'Keine',
  'feedback.logs.minutes': { one: 'Letzte Minute', other: 'Letzte {count} Minuten' },
  'feedback.logsHint': 'Auf 512 KB gekürzt, die neuesten bleiben. Sie können Dateinamen, E-Mail-Adressen und Anfragepfade enthalten; Datei-Tokens werden entfernt.',
  'feedback.send': 'Senden',
  'feedback.sending': 'Wird gesendet…',
  'feedback.sendFailed': 'Feedback konnte nicht gesendet werden',
  'feedback.thanks': 'Danke. Ihr Feedback wurde gesendet.',
  'rootLayout.more': 'Mehr',
  'rootLayout.logOut': 'Abmelden',
  'rootLayout.closeMenu': 'Menü schließen',
  'rootLayout.menu': 'Menü',
  'rootLayout.updateAvailable': 'Ein neueres Image ist verfügbar',
  'rootLayout.releaseAvailable': 'Version {version} ist verfügbar',
  'rootLayout.updateCheckFailed': 'Suche nach Updates fehlgeschlagen',
  'rootLayout.mainNav': 'Hauptnavigation',
  'rootLayout.skipToContent': 'Zum Inhalt springen',
  'rootLayout.statusFailed': 'Einrichtungsstatus konnte nicht geladen werden',
  'rootLayout.loading': 'Wird geladen...',

  'demoCountdown.badge': 'Demo · {text}',
  'demoCountdown.title': 'Demo: {text}, {note}',
  'demoCountdown.left': 'noch {clock}',
  'demoCountdown.thenReadOnly': 'danach schreibgeschützt, kurz darauf gelöscht',
  'demoCountdown.readOnly': 'Schreibgeschützt',
  'demoCountdown.deletedSoon': 'wird bald gelöscht',

  'chatSessionList.titleLabel': 'Chat-Titel',
  'chatSessionList.rename': 'Chat umbenennen',
  'chatSessionList.delete': 'Chat löschen',
  'chatSessionList.label': 'Chats',
  'chatSessionList.newChat': 'Neuer Chat',
  'chatSessionList.empty': 'Noch keine Chats.',

  'combobox.create': '„{text}“ anlegen',
  'combobox.noMatches': 'Keine Treffer',

  'providersBlock.readGuide': 'Anleitung „{label}“ lesen.',
  'providersBlock.saved': 'Anbieter gespeichert.',
  'providersBlock.saveFailed': 'Anbieter konnte nicht gespeichert werden',
  'providersBlock.deleted': 'Anbieter gelöscht.',
  'providersBlock.deleteFailed': 'Anbieter konnte nicht gelöscht werden',
  'providersBlock.deleteConfirm':
    'Anbieter „{name}“ löschen? Sein API-Schlüssel wird mit gelöscht.',
  'providers.builtInHint':
    'Läuft auf der CPU dieses Servers: keine Adresse und kein Schlüssel. Wählen Sie nach dem Speichern, was heruntergeladen wird.',
  'setupWizard.headingLanguageModel':
    'Sprachmodell hinzufügen',
  'setupWizard.localNext':
    'Weiter: Sprachmodell hinzufügen',
  'setupWizard.localLlmIntro':
    'Lemmary Engine liest und indiziert Ihre Dokumente jetzt, hat aber kein Sprachmodell. Das brauchen nur drei Dinge: das Extrahieren von Titel, Datum, Korrespondent und Tags, „KI fragen“ und Deep Research. Wählen Sie einen Anbieter dafür.',
  'setupWizard.localLlmSelfHosted':
    'So belassen, um OpenAI zu nutzen. Damit alles auf Ihrer eigenen Hardware bleibt, tragen Sie die OpenAI-kompatible Adresse eines eigenen Modellservers ein, etwa Ollama (http://<host>:11434/v1), llama.cpp oder vLLM; prüft er keinen Schlüssel, funktioniert jeder.',
  'setupWizard.localLlmSelfHostedChoose':
    'Ein eigener Modellserver (Ollama, llama.cpp, vLLM) ist OpenAI-kompatibel: Wählen Sie OpenAI und tragen Sie seine Adresse ein.',
  'setupWizard.localModelsIntro':
    'OCR und Suche sind auf diesem Server eingerichtet. Wählen Sie das Modell für die Allgemeine KI: Extraktion, „KI fragen“ und Deep Research.',
  'setupWizard.localOcrSummary':
    'OCR: Lemmary Engine, {model}',
  'setupWizard.localEmbedSummary':
    'Embeddings: Lemmary Engine, {model}',
  'setupWizard.localEmbedOff':
    'Embeddings: aus, die Suche findet Dokumente also über Stichworte. Später über „Verwalten“ unter Admin → KI hinzufügen.',
  'setupWizard.localStart':
    'Lemmary Engine einrichten',
  'providersBlock.builtIn':
    'integriert',
  'providersBlock.setupRequired':
    'Einrichtung nötig',
  'providersBlock.manage':
    'Verwalten',
  'providersBlock.localJobs':
    'OCR: {ocr} · Embeddings: {embedding}',
  'providersBlock.localUnused':
    'nicht verwendet',
  'localAi.title':
    'Lemmary Engine',
  'localAi.loading':
    'Wird geladen…',
  'localAi.loadFailed':
    'Der Status der Lemmary Engine konnte nicht geladen werden',
  'localAi.acceptFailed':
    'Die Lizenz konnte nicht gespeichert werden',
  'localAi.installFailed':
    'Der Download konnte nicht gestartet werden',
  'localAi.licenceTextFailed':
    'Der Lizenztext konnte hier nicht geladen werden. Sie finden ihn unter huggingface.co/llamaindex/OCRia-nano.',
  'localAi.intro':
    'Lemmary Engine liest und indiziert Ihre Dokumente auf der CPU dieses Servers, sodass sie ihn nie verlassen. Heruntergeladen wird erst, was Sie im nächsten Schritt wählen:',
  'localAi.introOcr':
    'OCR-Engine (LiteParse mit Tesseract): {size}',
  'localAi.introOcria':
    'Optional ein besseres OCR-Modell (OCRia-nano): {size}',
  'localAi.introEmbed':
    'Embedding-Engine (llama.cpp) und EmbeddingGemma-300M: {size}',
  'localAi.introCpu':
    'OCR und Indizierung belasten die CPU, solange sie laufen, Embeddings belegen etwa 0,4 GB Arbeitsspeicher. Die Dateien liegen in LOCAL_AI_DIR, außerhalb der Sicherung.',
  'localAi.introGeneral':
    'Extraktion, Chat und Recherche brauchen weiterhin ein Sprachmodell: Fügen Sie für die Allgemeine KI einen weiteren Anbieter hinzu.',
  'localAi.gemmaTitle':
    'Embeddings: EmbeddingGemma',
  'localAi.gemmaSummary':
    'EmbeddingGemma ist ein Modell von Google unter den Gemma-Nutzungsbedingungen. Sie dürfen es für jeden Zweck nutzen, auch kommerziell, solange Sie Googles Richtlinie zu verbotenen Nutzungen einhalten und die Bedingungen an alle weitergeben, mit denen Sie das Modell teilen.',
  'localAi.gemmaLinks':
    'Lesen Sie die {terms} und die {policy}.',
  'localAi.gemmaTerms':
    'Gemma-Nutzungsbedingungen',
  'localAi.gemmaPolicy':
    'Richtlinie zu verbotenen Nutzungen',
  'localAi.gemmaAccept':
    'Bedingungen akzeptieren und herunterladen ({size})',
  'localAi.gemmaSkip':
    'Embeddings überspringen: nur nach Stichworten suchen',
  'localAi.ocrTitle':
    'OCR',
  'localAi.ocriaSummary':
    'OCRia-nano liest Scans deutlich besser als Tesseract. Seine Lizenz, die OCRia-nano-1 Model License von LlamaIndex, erlaubt die private Nutzung, Forschung und die Nutzung durch Organisationen mit weniger als 2 Mio. US-Dollar Jahresumsatz und weniger als 2 Mio. US-Dollar eingeworbener Finanzierung. Es darf nie für einen Dienst oder als Teil eines Dienstes genutzt werden, der mit LlamaParse oder LlamaCloud konkurriert.',
  'localAi.ocriaText':
    'OCRia-nano-1 Model License',
  'localAi.ocriaAccept':
    'Lizenz akzeptieren und OCRia-nano verwenden ({size})',
  'localAi.useTesseract':
    'Tesseract verwenden ({size})',
  'localAi.keepEmbeddings':
    'Embeddings bei {name} belassen',
  'localAi.keepOcr':
    'OCR bei {name} belassen',
  'localAi.tesseractTitle':
    'Tesseract statt OCRia-nano verwenden?',
  'localAi.tesseractQuality':
    'Tesseract liest Scans deutlich schlechter. Bei 23 deutschen Rechnungen, gescannt mit 200 dpi, erkannte es 78 % der Wörter, OCRia-nano 99,8 %; bei 120 dpi 68 % gegenüber 97 %. Ein Wort, das die OCR übersieht, fehlt auch in Suche, Extraktion und Chat.',
  'localAi.tesseractSpeed':
    'Es ist schneller, etwa 0,6 s pro Seite gegenüber 1,2 s auf vier Kernen, kleiner im Download und braucht keine Lizenz.',
  'localAi.tesseractLater':
    'Sie können später über „Verwalten“ beim Anbieter wechseln; bereits gelesene Dokumente behalten ihren Text, bis sie neu verarbeitet werden.',
  'localAi.tesseractAnyway':
    'Trotzdem Tesseract verwenden',
  'localAi.backToOcria':
    'Zurück zu OCRia-nano',
  'localAi.wizardDownloading':
    'Wird heruntergeladen. Die Einrichtung geht weiter, sobald OCR bereit ist; Embeddings können später im Hintergrund fertig werden.',
  'localAi.embeddingsInBackground':
    'OCR ist bereit. Embeddings werden im Hintergrund weiter heruntergeladen und schalten sich selbst ein.',
  'localAi.notices':
    'Ebenfalls heruntergeladen, unter Open-Source-Lizenzen ohne Zustimmung: LiteParse, Tesseract und seine Sprachdaten (Apache 2.0), llama.cpp und ONNX Runtime (MIT).',
  'localAi.download':
    'Herunterladen und einrichten',
  'localAi.waiting': 'Wartet',
  'localAi.ready':
    'Bereit',
  'localAi.failed':
    'Fehlgeschlagen',
  'localAi.done':
    'Fertig. Ihre Auswahl ist jetzt der Lemmary Engine zugewiesen.',
  'localAi.downloading':
    'Wird heruntergeladen. Sie können dies schließen: Die Downloads laufen weiter, und jede Aufgabe wird zugewiesen, sobald ihre Dateien geprüft sind.',
  'localAi.failedHint':
    'Ein Download ist fehlgeschlagen. Versuchen Sie es erneut oder prüfen Sie, ob dieser Server github.com und huggingface.co erreicht.',
  'localAi.continueInBackground':
    'Im Hintergrund fortsetzen',
  'localAi.rowDownloading':
    '{done} von {total} heruntergeladen',
  'localAi.asset.llama':
    'llama.cpp-Server',
  'localAi.asset.embeddinggemma':
    'EmbeddingGemma-300M',
  'localAi.asset.lit':
    'LiteParse-OCR-Engine',
  'localAi.asset.tessdata':
    'Tesseract-Sprachdaten (Englisch, Deutsch, Russisch)',
  'localAi.asset.ocria':
    'OCRia-nano-Modell und ONNX Runtime',
  'providersBlock.title': 'Anbieter',
  'providersBlock.intro':
    'Ein Konto oder Endpunkt, auf dem die Modelle unten laufen. Welcher Anbieter welche Aufgabe übernehmen kann und was er kostet, steht unter {providersLink}; mit der {guidedLink} läuft einer kostenlos.',
  'providersBlock.providersLink': 'KI-Anbieter und Modelle',
  'providersBlock.guidedLink': 'geführten Einrichtung',
  'providersBlock.empty': 'Noch keine Anbieter.',
  'providersBlock.signedIn': 'angemeldet',
  'providersBlock.notSignedIn': 'nicht angemeldet',
  'providersBlock.keySet': 'Schlüssel hinterlegt',
  'providersBlock.missingKey': 'Schlüssel fehlt',
  'providersBlock.noKeyNeeded': 'kein Schlüssel nötig',
  'providersBlock.add': 'Anbieter hinzufügen',
  'providersBlock.alias': 'Alias',
  'providersBlock.catalog': 'Modellkatalog',
  'providersBlock.noCatalog': 'Keiner — kein Kontextfenster angezeigt',
  'providersBlock.baseUrl': 'Basis-URL',
  'providersBlock.apiKey': 'API-Schlüssel',
  'providersBlock.apiKeyKeep': 'API-Schlüssel (leer lassen, um ihn zu behalten)',
  'providersBlock.signInHint':
    'Speichern Sie den Anbieter zuerst und melden Sie sich dann in der Liste oben an. Chat, Extraktion, Deep Search und OCR können über das Abo laufen; Embeddings nicht, sie behalten ihren bisherigen Anbieter. {link}',
  'providersBlock.update': 'Anbieter aktualisieren',
  'providersBlock.save': 'Anbieter speichern',

  'setupWizard.passwordMismatch': 'Die Passwörter stimmen nicht überein.',
  'setupWizard.createAdminFailed': 'Administrator konnte nicht angelegt werden',
  'setupWizard.passkeyFailed': 'Passkey konnte nicht hinzugefügt werden',
  'setupWizard.enterOneKey': 'Geben Sie mindestens einen API-Schlüssel ein.',
  'setupWizard.saveProvidersFailed': 'Anbieter konnten nicht gespeichert werden',
  'setupWizard.enterKey': 'Geben Sie einen API-Schlüssel ein.',
  'setupWizard.chooseOcrProvider': 'Wählen Sie einen OCR-Anbieter.',
  'setupWizard.chooseExtractionProvider': 'Wählen Sie einen Anbieter für die Extraktion.',
  'setupWizard.chooseOcrModel': 'Wählen Sie ein OCR-Modell.',
  'setupWizard.chooseExtractionModel': 'Wählen Sie ein Modell für die Extraktion.',
  'setupWizard.chooseEmbeddingModel':
    'Wählen Sie ein Embedding-Modell oder setzen Sie den Embedding-Anbieter auf „Keiner“.',
  'setupWizard.stillIncomplete':
    'Die Einrichtung ist noch unvollständig. Fügen Sie einen OCR-Anbieter und einen Sprachmodell-Anbieter hinzu.',
  'setupWizard.saveModelsFailed': 'Modelle konnten nicht gespeichert werden',
  'setupWizard.stepAdmin': '1 · Administratorkonto',
  'setupWizard.stepPasskey': 'Optional · Passkey',
  'setupWizard.stepProviders': '2 · Anbieter',
  'setupWizard.stepModels': '3 · Modelle',
  'setupWizard.stepReady': 'Fertig',
  'setupWizard.headingAdmin': 'Administratorkonto anlegen',
  'setupWizard.headingPasskey': 'Passkey hinzufügen',
  'setupWizard.headingSignIn': 'Bei ChatGPT anmelden',
  'setupWizard.headingGuided': 'KI-Anbieter verbinden',
  'setupWizard.headingProvider': 'Anbieter hinzufügen',
  'setupWizard.headingModels': 'Modelle wählen',
  'setupWizard.headingDone': 'Einrichtung abgeschlossen',
  'setupWizard.adminIntro':
    'Dieses Konto verwaltet die Einstellungen und hat Zugriff auf PocketBase Admin.',
  'setupWizard.confirmPassword': 'Passwort bestätigen',
  'setupWizard.creating': 'Wird angelegt...',
  'setupWizard.createAdmin': 'Administrator anlegen',
  'setupWizard.passkeyIntro':
    'Melden Sie sich künftig per Fingerabdruck, Gesicht oder Geräte-PIN statt mit einem Passwort an. Passkeys können Sie jederzeit auf der Kontoseite hinzufügen oder entfernen.',
  'setupWizard.name': 'Name',
  'setupWizard.waitingDevice': 'Warten auf Ihr Gerät...',
  'setupWizard.createPasskey': 'Passkey erstellen',
  'setupWizard.skip': 'Vorerst überspringen',
  'setupWizard.signInIntro':
    '{alias} ist gespeichert, aber noch nicht angemeldet. Öffnen Sie den Link unten und geben Sie den Code ein; die Einrichtung geht von selbst weiter, sobald das Token gespeichert ist.',
  'setupWizard.differentProvider': 'Stattdessen einen anderen Anbieter hinzufügen',
  'setupWizard.guidedIntro':
    'Zwei Schlüssel decken alles ab: {mistral} liest Ihre Dokumente und ermöglicht die Suche nach Bedeutung, und ein weiterer Anbieter übernimmt das Denken — Extraktion, Chat und Deep Search.',
  'setupWizard.guidedLink': 'Folgen Sie der geführten Einrichtung der KI-Anbieter',
  'setupWizard.guidedNoAccount':
    'Noch kein Anbieterkonto? {link} — sie führt durch beide, und der Mistral-Schlüssel ist kostenlos.',
  'setupWizard.alreadyAdded': 'Bereits hinzugefügt: {names}',
  'setupWizard.mistralKey': 'Mistral-API-Schlüssel — Lesen und Suche',
  'setupWizard.mistralHint':
    'OCR und Embeddings, beides im kostenlosen Tarif. Mistral kann auch das Sprachmodell übernehmen, dieser Schlüssel allein reicht also für eine vollständige Installation.',
  'setupWizard.generalProvider': 'Allgemeiner KI-Anbieter',
  'setupWizard.providerKey': 'API-Schlüssel für {name}',
  'setupWizard.generalHint': 'Leer lassen, um alles über Mistral laufen zu lassen.',
  'setupWizard.continue': 'Weiter',
  'setupWizard.manual': 'Stattdessen einen Anbieter manuell hinzufügen',
  'setupWizard.where': 'Wo die KI läuft',
  'setupWizard.cloud': 'Cloud',
  'setupWizard.cloudHint': 'Gehostete APIs, ein oder zwei Schlüssel',
  'setupWizard.local':
    'Auf diesem Server',
  'setupWizard.localHint':
    'OCR und Suche mit Lemmary Engine',
  'setupWizard.localIntro':
    'Lemmary Engine liest und indiziert Ihre Dokumente auf der CPU dieses Servers, sodass sie ihn nie verlassen. Extraktion, Chat und Recherche brauchen weiterhin ein Sprachmodell, das Sie als Nächstes hinzufügen.',
  'setupWizard.manualIntro':
    'Fügen Sie einen Anbieter hinzu. OpenAI, OpenRouter oder Mistral können Extraktion und Chat übernehmen; Google Vision oder Mistral OCR übernehmen OCR, und ein einzelner Mistral-Anbieter deckt beides ab. Lemmary Engine übernimmt OCR und Embeddings auf diesem Server, ohne API-Schlüssel. Ein ChatGPT-Abo deckt Extraktion, Chat und OCR über den Platz ab, den Sie bereits bezahlen, ganz ohne API-Schlüssel — Sie melden sich stattdessen mit einem Code an.',
  'setupWizard.manualNoAccount':
    'Noch kein Anbieterkonto? {link} — ein kostenloser Mistral-Schlüssel für OCR, Opencode Go für das Sprachmodell.',
  'setupWizard.backToGuided': 'Zurück zur geführten Einrichtung',
  'setupWizard.modelsIntro':
    'Wählen Sie Anbieter und Modell für OCR und die Extraktion der Metadaten. Chat und Suche verwenden ebenfalls das Extraktionsmodell, Embeddings sind optional; Sie können alles später in den Einstellungen ändern.',
  'setupWizard.noLlm':
    'Fügen Sie einen Anbieter von OpenAI, OpenRouter, ChatGPT oder Mistral hinzu, um Extraktion und Chat zu aktivieren.',
  'setupWizard.embeddings': 'Embeddings',
  'setupWizard.embeddingsHelp':
    'Damit findet Deep Search Dokumente nach Bedeutung wie nach Stichwort, sodass eine Frage in einer Sprache ein Dokument in einer anderen erreicht. Setzen Sie den Anbieter auf „Keiner“, um nur nach Stichworten zu suchen; beim Einschalten wird das ganze Archiv eingebettet, nicht nur neue Uploads.',
  'setupWizard.finish': 'Einrichtung abschließen',
  'setupWizard.addAnother': 'Weiteren Anbieter hinzufügen',
  'setupWizard.doneIntro':
    'Ihr Administratorkonto und die Schlüssel für die Verarbeitung sind bereit. Sie können sie jederzeit in den Einstellungen ändern.',
  'setupWizard.missingConfig': 'Die Einrichtung meldet weiterhin fehlende Konfiguration.',
  'setupWizard.open': '{appName} öffnen',
  'setupWizard.blockedTitle': 'Einrichtung unvollständig',
  'setupWizard.blockedIntro':
    'Ein Administrator muss die Ersteinrichtung abschließen, bevor die App verwendet werden kann.',

  'activity.title': 'Aktivität',
  'activity.intro':
    'Was die Pipeline mit Ihren Dokumenten macht und was angehalten wurde oder fehlgeschlagen ist. Kürzlich abgebrochene und fehlgeschlagene Aufträge bleiben aufgelistet, damit abgeschlossene Arbeit hier auffindbar bleibt.',
  'activity.heldSchedule': 'Die Verarbeitung pausiert außerhalb der festgelegten Zeiten. Sie wird um {time} ({zone}) fortgesetzt.',
  'activity.heldInstalling':
    'Die Verarbeitung pausiert, bis das OCR-Modell der Lemmary Engine installiert ist. Sie wird von selbst fortgesetzt, sobald die Dateien da sind; ist der Download fehlgeschlagen, wiederholen Sie ihn über „Verwalten“ unter Admin → KI → Anbieter.',
  'activity.heldOffline':
    'Die Verarbeitung pausiert: Der KI-Server antwortet nicht. Sie wird von selbst fortgesetzt, sobald er wieder erreichbar ist.',
  'activity.stopping': 'Wird angehalten...',
  'activity.stopAll': 'Alle anhalten',
  'activity.deleting': 'Wird gelöscht...',
  'activity.deleteUnprocessed': 'Unverarbeitete löschen',
  'activity.notStopped': {
    one: '{count} Auftrag in der Warteschlange konnte nicht angehalten werden.',
    other: '{count} Aufträge in der Warteschlange konnten nicht angehalten werden.',
  },
  'activity.nothingToStop': 'In der Warteschlange war nichts anzuhalten.',
  'activity.stopped': {
    one: '{count} Auftrag in der Warteschlange angehalten.',
    other: '{count} Aufträge in der Warteschlange angehalten.',
  },
  'activity.runningFinishes': 'Das Dokument, das gerade verarbeitet wird, wird noch fertiggestellt.',
  'activity.stoppedNote':
    'Sie werden als abgebrochen aufgeführt, und „Erneut verarbeiten“ stellt sie wieder in die Warteschlange. Ein Import, der noch entpackt wird, fügt weiter Aufträge hinzu -- halten Sie erneut an, sobald er fertig ist.',
  'activity.stopError': 'Die Warteschlange konnte nicht angehalten werden',
  'activity.nothingToDiscard': 'Nichts Unverarbeitetes zu löschen.',
  'activity.confirmDiscard': {
    one: 'Bis zu {count} unverarbeitetes Dokument löschen ({queued} in der Warteschlange, {cancelled} abgebrochen)?',
    other:
      'Bis zu {count} unverarbeitete Dokumente löschen ({queued} in der Warteschlange, {cancelled} abgebrochen)?',
  },
  'activity.confirmDiscardNote':
    'Die Originaldateien werden ebenfalls gelöscht. Fehlgeschlagene Dokumente bleiben unberührt, ebenso Dokumente, die bereits einmal verarbeitet wurden und nur erneut in der Warteschlange stehen. Dies kann nicht rückgängig gemacht werden.',
  'activity.deleted': { one: '{count} Dokument gelöscht.', other: '{count} Dokumente gelöscht.' },
  'activity.kept': {
    one: '{count} Dokument wurde behalten: bereits verarbeitet, nur erneut eingereiht.',
    other: '{count} Dokumente wurden behalten: bereits verarbeitet, nur erneut eingereiht.',
  },
  'activity.notDeleted': '{count} konnten nicht gelöscht werden.',
  'activity.discardError': 'Die unverarbeiteten Dokumente konnten nicht gelöscht werden',
  'activity.loading': 'Warteschlange wird geladen...',
  'activity.empty':
    'Die Warteschlange ist leer, und am letzten Tag wurde nichts abgebrochen und nichts ist fehlgeschlagen.',
  'activity.inProgress': 'In Bearbeitung',
  'activity.recentlyCancelled': 'Kürzlich abgebrochen',
  'activity.recentlyFailed': 'Kürzlich fehlgeschlagen',
  'activity.showingFirst':
    'Die ersten {shown} von {total} werden angezeigt. Die übrigen erscheinen, sobald diese abgeschlossen sind.',
  'activity.reprocessError': 'Erneute Verarbeitung fehlgeschlagen',
  'activity.queueing': 'Wird eingereiht...',
  'activity.reprocess': 'Erneut verarbeiten',

  'inbox.title': 'Posteingang',
  'inbox.intro':
    'Alles, womit die Pipeline noch nicht fertig ist: wartet auf Prüfung, wird noch verarbeitet oder ist fehlgeschlagen.',
  'inbox.empty': 'Nichts wartet.',

  'export.title': 'Archiv exportieren',
  'export.intro':
    'Laden Sie eine vollständige Sicherung Ihrer Bibliothek als einzelne ZIP-Datei herunter. Sie lässt sich in diese oder jede andere Lemmary-Instanz unter {link} wiederherstellen.',
  'export.introLink': 'Import → Lemmary-Archiv',
  'export.contains': 'Das Archiv enthält',
  'export.originals': 'jede Originaldatei, die Sie hochgeladen haben',
  'export.ocrSidecar': 'eine {code}-Begleitdatei mit dem extrahierten Text',
  'export.metadataSidecar':
    'eine {code}-Begleitdatei mit Titeln, Tags, Daten und weiteren extrahierten Feldern',
  'export.thumbnails':
    'die erzeugten Vorschaubilder sowie alle Ihre Tags, Korrespondenten und Dokumenttypen',
  'export.notIncluded':
    'Einstellungen und API-Schlüssel sind nicht enthalten — sie gehören zur Instanz, nicht zu Ihren Dokumenten.',
  'export.preparing': 'Archiv wird vorbereitet…',
  'export.download': 'Sicherung herunterladen',
  'export.started': 'Download des Archivs gestartet.',
  'export.error': 'Download fehlgeschlagen',

  'index.title': 'Dokumente',
  'index.intro': 'Hochladen, suchen und KI-extrahierte Metadaten prüfen.',
  'index.exportFiltered': 'Gefilterte Dokumente exportieren',
  'index.exportError': 'Export fehlgeschlagen',
  'index.aiSearch': 'KI-gestützte Suche',
  'index.loading': 'Dokumente werden geladen...',
  'index.noMatches': 'Keine Dokumente entsprechen Ihren Filtern.',
  'index.empty': 'Noch keine Dokumente.',
  'index.uploadFirst': 'Laden Sie Ihr erstes Dokument hoch',

  'search.hint': 'Dokumente finden und auflisten.',
  'search.wrongPage': 'Dieser Chat gehört zu einer anderen Seite.',
  'search.unsaved':
    'Diese Antwort konnte nicht gespeichert werden, daher erscheint der Chat nicht in Ihrem Verlauf.',
  'search.searching': 'Wird gesucht...',
  'search.emptyHint': 'Versuchen Sie etwa: „Klempnerrechnung vom letzten Sommer wegen des Lecks“',
  'search.placeholder': 'Beschreiben Sie, wonach Sie suchen...',
  'search.search': 'Suche',
  'search.lockedHint':
    'Für diesen Chat festgelegt. Starten Sie einen neuen, um mit einem anderen Modell zu suchen.',
  'search.bindingHelp': 'Beantwortet diese Suche anstelle des allgemeinen KI-Modells aus den Einstellungen.',

  'research.title': 'Deep Research',
  'research.hint': 'Liest die Dokumente und antwortet mit Quellenangaben. {link}.',
  'research.howItWorks': 'So funktioniert es',
  'research.researching': 'Wird recherchiert...',
  'research.emptyHint':
    'Versuchen Sie etwa: „Wie viel habe ich 2024 für das Auto ausgegeben?“ Mit @ hängen Sie ein Dokument an, bei dem die Recherche beginnt.',
  'research.forkTitle':
    'Diesen Chat bis zu dieser Antwort kopieren und dort weitermachen; dieser bleibt unverändert.',
  'research.fork': 'Ab hier abzweigen',
  'research.placeholder': 'Stellen Sie eine Frage zu Ihren Dokumenten...',
  'research.research': 'Recherchieren',
  'research.lockedHint':
    'Für diesen Chat festgelegt. Starten Sie einen neuen, um mit einem anderen Modell zu recherchieren.',
  'research.bindingHelp':
    'Steuert die Recherche-Schleife. Massenhaft gelesene Dokumente bleiben beim allgemeinen KI-Modell aus den Einstellungen.',
  'research.unfinished':
    'Diese Frage wurde nicht fertig beantwortet. Die bisherige Recherche bleibt erhalten.',
  'research.continue': 'Fortsetzen',
  'research.incomplete':
    'Diese Antwort wurde abgeschnitten, bevor sie fertig war. Fragen Sie erneut, um den Rest zu erhalten.',
  'research.contextUsed': 'Genutzter Kontext: {usage}',
  'research.contextLive': 'Kontext: {usage}',
  'research.researchingArchive': 'Ihr Archiv wird durchsucht…',
  'research.steps': { one: '{count} Rechercheschritt', other: '{count} Rechercheschritte' },
  'research.scopeAll': 'Umfang: alle Dokumente',
  'research.scopeCount': { one: 'Umfang: {count} Dokument', other: 'Umfang: {count} Dokumente' },
  'research.scopeCounting': 'Umfang: Dokumente werden gezählt…',
  'research.scopeUnknown': 'Umfang: gefilterte Dokumente (Anzahl nicht verfügbar)',
  'research.scopeEmpty': 'Keine Dokumente entsprechen den Recherchefiltern.',

  'bulk.title': 'Massenaktionen',
  'bulk.unknownTag': 'Unbekannter Tag',
  'bulk.removeTag': '{name} entfernen',
  'bulk.addTag': 'Tag hinzufügen...',
  'bulk.createTagError': 'Der Tag konnte nicht erstellt werden',
  'bulk.toolbar': 'Massenaktionen',
  'bulk.selectPrompt': 'Wählen Sie Dokumente aus, um sie zu bearbeiten.',
  'bulk.selected': '{count} ausgewählt',
  'bulk.selectAll': 'Alle auf der Seite auswählen',
  'bulk.unselectAll': 'Auswahl aufheben',
  'bulk.groupReview': 'Prüfen',
  'bulk.markReviewed': 'Als geprüft markieren',
  'bulk.markUnreviewed': 'Als ungeprüft markieren',
  'bulk.markedUnreviewed': {
    one: '{count} Dokument als ungeprüft markiert.',
    other: '{count} Dokumente als ungeprüft markiert.',
  },
  'bulk.markUnreviewedError': 'Konnte nicht als ungeprüft markiert werden',
  'bulk.groupOrganize': 'Organisieren',
  'bulk.assignTagsPanel': 'Tags zuweisen…',
  'bulk.unassignTagsPanel': 'Tags entfernen…',
  'bulk.sharePanel': 'Teilen…',
  'bulk.groupProcessing': 'Verarbeitung',
  'bulk.reprocessPanel': 'Erneut verarbeiten…',
  'bulk.tagsToAssign': 'Zuzuweisende Tags',
  'bulk.pickOrCreateTags': 'Tags auswählen oder erstellen...',
  'bulk.assign': 'Zuweisen',
  'bulk.tagged': { one: '{count} Dokument getaggt.', other: '{count} Dokumente getaggt.' },
  'bulk.assignError': 'Tags konnten nicht zugewiesen werden',
  'bulk.tagsToUnassign': 'Zu entfernende Tags',
  'bulk.pickTagsToRemove': 'Zu entfernende Tags auswählen...',
  'bulk.unassign': 'Entfernen',
  'bulk.untagged': {
    one: 'Tags von {count} Dokument entfernt.',
    other: 'Tags von {count} Dokumenten entfernt.',
  },
  'bulk.unassignError': 'Tags konnten nicht entfernt werden',
  'bulk.noRecipients': 'Keine anderen Konten',
  'bulk.shareWithPlaceholder': 'Teilen mit...',
  'bulk.shareWith': 'Teilen mit',
  'bulk.share': 'Teilen',
  'bulk.shared': { one: '{count} Dokument geteilt.', other: '{count} Dokumente geteilt.' },
  'bulk.sharedSome': {
    one: '{count} Dokument geteilt; {already} waren es bereits.',
    other: '{count} Dokumente geteilt; {already} waren es bereits.',
  },
  'bulk.shareError': 'Teilen fehlgeschlagen',
  'bulk.reprocessSteps': 'Schritte zur erneuten Verarbeitung',
  'bulk.setFieldPanel': 'Feld setzen…',
  'bulk.setFieldTitle': 'Feld setzen',
  'bulk.setFieldIntro': {
    one: 'Setzt ein Feld im {count} ausgewählten Dokument. Die übrigen Felder bleiben unverändert.',
    other: 'Setzt ein Feld in den {count} ausgewählten Dokumenten. Die übrigen Felder bleiben unverändert.',
  },
  'bulk.field': 'Feld',
  'bulk.pickField': 'Feld wählen...',
  'bulk.value': 'Wert',
  'bulk.pickValue': 'Wert wählen...',
  'bulk.pickOrCreateValue': 'Namen wählen oder eingeben...',
  'bulk.apply': 'Anwenden',
  'bulk.clearField': 'Feld leeren',
  'bulk.fieldSet': {
    one: '{field} in {count} Dokument gesetzt.',
    other: '{field} in {count} Dokumenten gesetzt.',
  },
  'bulk.fieldCleared': {
    one: '{field} in {count} Dokument geleert.',
    other: '{field} in {count} Dokumenten geleert.',
  },
  'bulk.setFieldError': 'Feld konnte nicht gesetzt werden',

  'rules.triggerProcessed': 'Ein Dokument wird verarbeitet',
  'rules.triggerEdited': 'Ich ändere seine Tags oder Felder',
  'rules.actionAddTag': 'Tag hinzufügen',
  'rules.actionRemoveTag': 'Tag entfernen',
  'rules.actionSetField': 'Setzen',
  'rules.actionRequireReview': 'Zur Prüfung in den Eingang legen',
  'rules.actionAIExtract': 'Felder mit KI ausfüllen',
  'rules.actionWebhook': 'Webhook aufrufen',
  'rules.opIs': 'ist',
  'rules.opIsNot': 'ist nicht',
  'rules.opHas': 'enthalten',
  'rules.opHasNot': 'nicht enthalten',
  'rules.opContains': 'enthält',
  'rules.opNotContains': 'enthält nicht',
  'rules.opMatches': 'passt auf das Muster',
  'rules.opGreater': 'ist größer als',
  'rules.opLess': 'ist kleiner als',
  'rules.opAfter': 'ist nach',
  'rules.opBefore': 'ist vor',
  'rules.opIsSet': 'ist ausgefüllt',
  'rules.opIsNotSet': 'ist leer',
  'rules.subjectDocumentType': 'Dokumenttyp',
  'rules.subjectCorrespondent': 'Korrespondent',
  'rules.subjectTag': 'Tags',
  'rules.subjectTitle': 'Titel',
  'rules.subjectText': 'Dokumenttext',
  'rules.subjectConfidence': 'KI-Konfidenz (0 bis 1)',
  'rules.subjectAI': 'KI',
  'rules.opAnswersYes': 'beantwortet mit Ja',
  'rules.opAnswersNo': 'beantwortet mit Nein',
  'rulesPage.aiQuestionPlaceholder': 'Ist das eine letzte Mahnung?',
  'rulesPage.aiQuestionHint':
    'Eine KI-Frage kostet eine Anfrage je Dokument, das bis hierher kommt, mit dem Extraktionsmodell. Sie wird erst gestellt, wenn alle anderen Bedingungen zutreffen, und sieht die Metadaten und den Text des Dokuments.',
  'rules.missing': '(gelöscht)',
  'rulesApi.saveFailed': 'Die Regel konnte nicht gespeichert werden.',
  'rulesPage.globalTitle': 'Regeln für alle',
  'rulesPage.globalIntro':
    'Diese Regeln laufen für die Dokumente aller Benutzer, vor deren eigenen Regeln. Tags, Dokumenttypen und Korrespondenten gehören jedem Benutzer selbst, darum nennt eine Regel sie beim Namen: Eine Bedingung trifft auf den Tag oder Typ dieses Namens beim jeweiligen Benutzer zu, und eine Aktion, die einen Tag hinzufügt oder einen Typ setzt, legt ihn in dessen Liste an, wenn es ihn dort noch nicht gibt.',
  'rulesPage.pickOrName': 'Auswählen oder Namen eingeben…',
  'rulesPage.title': 'Regeln',
  'rulesPage.intro':
    'Wenn-dann-Automatisierung für Ihre Dokumente: Wird ein Dokument verarbeitet oder ändern Sie seine Tags oder Felder, führt jede Regel, deren Bedingungen alle zutreffen, ihre Aktionen aus.',
  'rulesPage.order':
    'Regeln laufen von oben nach unten, jede einmal, und eine Regel sieht, was die Regeln darüber geändert haben. Webhooks werden zuletzt gesendet, mit dem Dokument, wie es gespeichert ist.',
  'rulesPage.docs': 'So funktionieren Regeln',
  'rulesPage.yourRules': 'Ihre Regeln',
  'rulesPage.add': 'Regel hinzufügen',
  'rulesPage.empty': 'Noch keine Regeln.',
  'rulesPage.always': 'Immer',
  'rulesPage.if': 'Wenn',
  'rulesPage.and': 'und',
  'rulesPage.enabled': 'An',
  'rulesPage.moveUp': '{name} nach oben',
  'rulesPage.moveDown': '{name} nach unten',
  'rulesPage.edit': 'Bearbeiten',
  'rulesPage.deleteConfirm': 'Die Regel „{name}“ löschen? Was sie an Dokumenten schon geändert hat, bleibt.',
  'rulesPage.addTitle': 'Neue Regel',
  'rulesPage.editTitle': 'Regel bearbeiten',
  'rulesPage.name': 'Name',
  'rulesPage.namePlaceholder': 'Zu zahlende Rechnungen',
  'rulesPage.when': 'Ausführen, wenn',
  'rulesPage.conditions': 'Wenn all das zutrifft',
  'rulesPage.noConditions': 'Keine Bedingungen: Die Regel läuft für jedes Dokument.',
  'rulesPage.addCondition': 'Bedingung hinzufügen',
  'rulesPage.actions': 'Dann',
  'rulesPage.addAction': 'Aktion hinzufügen',
  'rulesPage.actionsHint': 'Aktionen laufen in dieser Reihenfolge.',
  'rulesPage.saving': 'Speichern…',
  'rulesPage.remove': '{what} entfernen',
  'rulesPage.conditionN': 'Bedingung {n}',
  'rulesPage.actionN': 'Aktion {n}',
  'rulesPage.subject': 'Feld',
  'rulesPage.comparison': 'Vergleich',
  'rulesPage.value': 'Wert',
  'rulesPage.pick': 'Auswählen…',
  'rulesPage.noValues': 'Noch nichts zur Auswahl',
  'rulesPage.patternPlaceholder': 'regulärer Ausdruck, z. B. (?i)mahnung',
  'rulesPage.actionType': 'Aktion',
  'rulesPage.field': 'Feld',
  'rulesPage.reviewHint': 'Das Dokument wartet im Eingang, bis jemand es als geprüft markiert.',
  'rulesPage.aiNoFields': 'Ihr Administrator hat noch keine Dokumentfelder angelegt.',
  'rulesPage.aiFields': 'Auszufüllende Felder',
  'rulesPage.aiPrompt': 'Anweisungen für die KI',
  'rulesPage.aiPromptPlaceholder': 'Der Betrag ist der Bruttobetrag, nicht der Nettobetrag.',
  'rulesPage.aiHint':
    'Eine zusätzliche KI-Anfrage je passendem Dokument, mit dem Extraktionsmodell. Felder, die schon einen Wert haben, bleiben unverändert.',
  'rulesPage.webhookUrl': 'URL',
  'rulesPage.webhookSecret': 'Signaturgeheimnis (optional)',
  'rulesPage.webhookHint':
    'Ein POST mit dem Dokument als JSON. Mit Geheimnis trägt der Header X-Lemmary-Signature sha256= und den HMAC-SHA256 des Bodys. Ein fehlgeschlagener Aufruf wird am Dokument angezeigt und nicht wiederholt.',

  'optionsPage.title': 'Feldoptionen',
  'optionsPage.intro':
    'Ihre eigenen Werte für Felder wie Korrespondent und Dokumenttyp. Die Extraktion verwendet diese Namen wieder und legt nur dann einen neuen an, wenn keiner passt. Benennen Sie einen um, um die Schreibweise zu korrigieren, führen Sie zwei zusammen, die dasselbe meinen, oder legen Sie einen an, um ihn an einem Dokument oder in einer Regel auszuwählen.',
  'optionsPage.loading': 'Wird geladen...',
  'optionsPage.empty': 'Noch keine.',
  'optionsPage.name': 'Name',
  'optionsPage.new': 'Neu: {field}',
  'optionsPage.add': 'Hinzufügen',
  'optionsPage.findDocuments': 'Dokumente finden',
  'optionsPage.added': '„{name}“ hinzugefügt.',
  'optionsPage.rename': 'Umbenennen',
  'optionsPage.renamed': 'Umbenannt in „{name}“.',
  'optionsPage.merge': 'Zusammenführen',
  'optionsPage.mergeInto': '„{name}“ zusammenführen mit',
  'optionsPage.mergeTarget': 'Zusammenführen mit',
  'optionsPage.pickTarget': 'Auswählen',
  'optionsPage.confirmMerge':
    '„{from}“ mit „{into}“ zusammenführen? Seine Dokumente und Regeln gehen an „{into}“, und „{from}“ wird gelöscht.',
  'optionsPage.merged': {
    one: '„{from}“ mit „{into}“ zusammengeführt; {count} Dokument verschoben.',
    other: '„{from}“ mit „{into}“ zusammengeführt; {count} Dokumente verschoben.',
  },
  'optionsPage.mergeError': 'Zusammenführen fehlgeschlagen',
  'optionsPage.confirmDelete': '„{name}“ löschen? Dokumente, die ihn haben, bleiben ohne.',
  'optionsPage.deleted': '„{name}“ gelöscht.',
  'optionsPage.saveError': 'Die Änderung konnte nicht gespeichert werden',
  'optionsPage.duplicateName': '„{name}“ gibt es bereits.',
  'tagsPage.title': 'Tags',
  'tagsPage.intro':
    'Ihr Tag-Vokabular. Die Verarbeitung weist Tags aus dieser Liste zu und erfindet nie neue, ein Tag existiert also erst, wenn Sie ihn hier anlegen.',
  'tagsPage.introFind':
    'Ein neuer Tag wird nicht auf Dokumente angewendet, die bereits im Archiv sind. „Dokumente finden“ sucht danach, sodass Sie die passenden öffnen und auf ihren eigenen Seiten kostenlos taggen können.',
  'tagsPage.costTitle': 'Was die Zuweisung mit KI kostet',
  'tagsPage.costReads':
    'Ihr Modell liest jedes Dokument, dem die abgefragten Tags fehlen, und Ihr Anbieter berechnet jedes einzelne. Nichts läuft, bevor Sie eine Schaltfläche drücken — einen Tag nur anzulegen kostet nichts.',
  'tagsPage.costTogether':
    '{strong} Ein Dokument wird einmal gelesen, egal wonach gefragt wird, daher kostet ein Lauf über fünf Tags etwa so viel wie einer über einen Tag. Fünf getrennte Läufe lesen das Archiv fünfmal.',
  'tagsPage.costTogetherStrong': 'Mehrere Tags ankreuzen und gemeinsam ausführen.',
  'tagsPage.costLimit':
    'Höchstens {max} Dokumente pro Lauf, die neuesten zuerst. Führen Sie ihn für den Rest erneut aus.',
  'tagsPage.costOnlyTags':
    'Es werden nur Tags hinzugefügt — Titel, Datum oder Korrespondent ändern sich nicht. Eine spätere erneute Verarbeitung ersetzt die Tags eines Dokuments jedoch vollständig und verwirft, was hier zugewiesen wurde.',
  'tagsPage.colorFor': 'Farbe für {name}',
  'tagsPage.clearColorFor': 'Farbe für {name} entfernen',
  'tagsPage.include': '{name} einbeziehen',
  'tagsPage.tagName': 'Tag-Name',
  'tagsPage.findDocuments': 'Dokumente finden',
  'tagsPage.assignWithAI': 'Mit KI zuweisen',
  'tagsPage.rename': 'Umbenennen',
  'tagsPage.quoted': '„{name}“',
  'tagsPage.anyOfTags': { one: 'einen von {count} Tags', other: 'einen von {count} Tags' },
  'tagsPage.added': '„{name}“ hinzugefügt.',
  'tagsPage.createError': 'Der Tag konnte nicht erstellt werden',
  'tagsPage.renamed': 'In „{name}“ umbenannt.',
  'tagsPage.renameError': 'Der Tag konnte nicht umbenannt werden',
  'tagsPage.nothingToAssign':
    'Jedes Dokument trägt bereits {label}, oder keines hat Text zum Beurteilen.',
  'tagsPage.assignCapped': 'Diesmal laufen nur die {limit} neuesten von {total}.',
  'tagsPage.confirmAssign': {
    one: 'Das Modell fragen, ob dieses Dokument {label} verdient?',
    other: 'Das Modell fragen, welche dieser {count} Dokumente {label} verdienen?',
  },
  'tagsPage.confirmAssignCost': {
    one: 'Ihr Modell liest das Dokument, und Ihr Anbieter stellt es in Rechnung.',
    other: 'Ihr Modell liest alle {count} Dokumente, und Ihr Anbieter berechnet jedes einzelne.',
  },
  'tagsPage.confirmAssignNote':
    'Es werden nur Tags hinzugefügt; sonst ändert sich nichts an den Dokumenten.',
  'tagsPage.assigned': '{assigned} von {asked} getaggt; {declined} verdienten nichts.',
  'tagsPage.assignedWithFailures':
    '{assigned} von {asked} getaggt; {declined} verdienten nichts, {failed} fehlgeschlagen.',
  'tagsPage.assignError': 'Die Tags konnten nicht zugewiesen werden',
  'tagsPage.confirmDelete':
    '„{name}“ löschen? Der Tag wird von jedem Dokument entfernt, das ihn trägt.',
  'tagsPage.deleted': '„{name}“ gelöscht.',
  'tagsPage.deleteError': 'Der Tag konnte nicht gelöscht werden',
  'tagsPage.confirmDeleteTicked': {
    one: 'Diesen Tag löschen?',
    other: 'Diese {count} Tags löschen?',
  },
  'tagsPage.confirmDeleteTickedNote':
    'Sie werden von jedem Dokument entfernt, das sie trägt.',
  'tagsPage.deletedTicked': { one: '{count} Tag gelöscht.', other: '{count} Tags gelöscht.' },
  'tagsPage.deleteTickedError': 'Die Tags konnten nicht gelöscht werden',
  'tagsPage.colorError': 'Die Farbe konnte nicht gespeichert werden',
  'tagsPage.yourTags': 'Ihre Tags',
  'tagsPage.tickNone': 'Keine ankreuzen',
  'tagsPage.tickAll': 'Alle ankreuzen',
  'tagsPage.working': 'Wird bearbeitet...',
  'tagsPage.assignTicked': '{count} angekreuzte mit KI zuweisen',
  'tagsPage.assignTickedNone': 'Angekreuzte mit KI zuweisen',
  'tagsPage.deleteSelected': 'Ausgewählte löschen',
  'tagsPage.loading': 'Wird geladen...',
  'tagsPage.empty':
    'Noch keine Tags. Solange Sie keinen anlegen, werden Dokumente ohne Tags verarbeitet.',
  'tagsPage.newTag': 'Neuer Tag',
  'tagsPage.newTagPlaceholder': 'Rechnungen',
  'tagsPage.newTagHint':
    'Halten Sie Tags allgemein genug, um sie wiederzuverwenden — ein Tag, der nur zu einem Dokument passt, ist ein Titel, kein Tag.',
  'tagsPage.addTag': 'Tag hinzufügen',

  'documentAsk.wrongDocument': 'Dieser Chat gehört zu einem anderen Dokument.',
  'documentAsk.renameError': 'Der Chat konnte nicht umbenannt werden',
  'documentAsk.confirmDelete':
    '„{title}“ löschen? Dies kann nicht rückgängig gemacht werden.',
  'documentAsk.deleteError': 'Der Chat konnte nicht gelöscht werden',
  'documentAsk.backToDocument': 'Zurück zum Dokument',
  'documentAsk.title': 'KI fragen: {title}',
  'documentAsk.intro':
    'Fragen werden mit dem OCR-Text des Dokuments als Kontext beantwortet. Chats werden gespeichert.',
  'documentAsk.noOcr':
    'Dieses Dokument hat noch keinen OCR-Text. Führen Sie die vollständige Verarbeitung aus, bevor Sie Fragen stellen.',
  'documentAsk.chats': 'Chats ({count})',
  'documentAsk.thinking': 'Denkt nach...',
  'documentAsk.emptyHint':
    'Stellen Sie eine Frage zu diesem Dokument, zum Beispiel: „Wie hoch ist der Gesamtbetrag?“',
  'documentAsk.placeholder': 'Stellen Sie eine Frage zu diesem Dokument...',
  'documentAsk.send': 'Senden',
  'documentAsk.sending': 'Wird gesendet...',
  'documentAsk.chat': 'Chat',
  'documentAsk.lockedHint':
    'Für diese Unterhaltung festgelegt. Starten Sie einen neuen Chat, um ein anderes Modell zu fragen.',
  'documentAsk.bindingHelp': 'Beantwortet Fragen zu diesem Dokument.',
  'documentAsk.backToDocuments': 'Zurück zu den Dokumenten',

  'documentPage.viewOriginal': 'Original',
  'documentPage.viewTranslated': 'Übersetzt',
  'documentPage.viewBoth': 'Nebeneinander',
  'documentPage.backToInbox': 'Zurück zum Posteingang',
  'documentPage.backToDocuments': 'Zurück zu den Dokumenten',
  'documentPage.loadError': 'Dokument konnte nicht geladen werden',
  'documentPage.extractNeedsOcr':
    'Das Extrahieren von Metadaten erfordert OCR-Text. Wählen Sie OCR aus oder führen Sie zuerst OCR aus.',
  'documentPage.confirmReprocess': 'Diese Schritte erneut ausführen?',
  'documentPage.confirmModels': 'Modelle: {models}',
  'documentPage.confirmOverwrite': 'Vorhandene Metadaten können überschrieben werden.',
  'documentPage.overwriteCustomFields': 'Eigene Felder überschreiben',
  'documentPage.overwriteCustomFieldsHint':
    'Ersetzt bereits gesetzte Werte, auch eingetippte, überall dort, wo die Extraktion einen findet. Ausgeschaltet füllt sie nur leere Felder.',
  'documentPage.queued': 'Dokument zur erneuten Verarbeitung eingereiht ({steps}).',
  'documentPage.reprocessError': 'Dokument konnte nicht erneut verarbeitet werden',
  'documentPage.confirmDelete':
    '„{title}“ löschen?\n\nDadurch wird das Dokument endgültig entfernt. Dies kann nicht rückgängig gemacht werden.',
  'documentPage.deleteError': 'Dokument konnte nicht gelöscht werden',
  'documentPage.markedReviewed': 'Als geprüft markiert.',
  'documentPage.markReviewedError': 'Konnte nicht als geprüft markiert werden',
  'documentPage.addedTag': 'Tag „{name}“ hinzugefügt.',
  'documentPage.addTagError': 'Der Tag konnte nicht hinzugefügt werden',
  'documentPage.saved': 'Metadaten gespeichert.',
  'documentPage.saveError': 'Metadaten konnten nicht gespeichert werden',
  'documentPage.loading': 'Dokument wird geladen...',
  'documentPage.notFound': 'Dokument nicht gefunden.',
  'documentPage.duplicateOf': 'Mögliches Duplikat von {link}.',
  'documentPage.duplicateReview':
    'Löschen Sie das, das Sie nicht benötigen, oder markieren Sie dieses als geprüft, um beide zu behalten.',
  'documentPage.lowConfidence':
    'Die erkannten Angaben könnten falsch sein: Die Extraktionssicherheit lag bei {pct} %, unter {min} %.',
  'documentPage.waitingForReview': 'Wartet auf Ihre Prüfung.',
  'documentPage.checkReview':
    'Prüfen Sie die Angaben und speichern Sie Ihre Korrekturen, oder markieren Sie das Dokument als geprüft.',
  'documentPage.status': 'Status: {status}',
  'documentPage.preview': 'Vorschau',
  'documentPage.openFile': 'Datei öffnen',
  'documentPage.hideJobDetails': 'Details zum Verarbeitungsauftrag ausblenden',
  'documentPage.showJobDetails': 'Details zum Verarbeitungsauftrag anzeigen',
  'documentPage.hideJob': 'Verarbeitungsauftrag ausblenden',
  'documentPage.showJob': 'Verarbeitungsauftrag anzeigen',
  'documentPage.job': 'Auftrag',
  'documentPage.lockMetadata': 'Bearbeitung der Metadaten sperren',
  'documentPage.unlockMetadata': 'Bearbeitung der Metadaten entsperren',
  'documentPage.lockDiscard': 'Bearbeitung sperren und ungespeicherte Änderungen verwerfen',
  'documentPage.unlockEditing': 'Bearbeitung entsperren',
  'documentPage.lockFirst': 'Sperren Sie zuerst die Bearbeitung',
  'documentPage.marking': 'Wird markiert...',
  'documentPage.askTitle': 'Fragen zu diesem Dokument stellen',
  'documentPage.askNeedsOcr': 'OCR-Text erforderlich, bevor Sie die KI fragen können',
  'documentPage.askAI': 'KI fragen',
  'documentPage.processingJob': 'Verarbeitungsauftrag',
  'documentPage.jobTotal': 'gesamt: {duration}',
  'documentPage.noJob':
    'Für dieses Dokument ist kein Verarbeitungsauftrag verzeichnet. Es wurde aus einem Export importiert oder hinzugefügt, bevor die Pipeline einen Verlauf führte. Eine erneute Verarbeitung unten legt einen an und führt die gewählten Schritte aus.',
  'documentPage.reprocessHint':
    'Wählen Sie, welche Pipeline-Schritte ausgeführt werden. Ausgewählte Schritte werden erzwungen erneut ausgeführt, auch wenn bereits eine Ausgabe existiert.',
  'documentPage.stepNeedsOcr': 'OCR-Text erforderlich, oder wählen Sie OCR aus',
  'documentPage.reprocessing': 'Wird erneut verarbeitet...',
  'documentPage.reprocessSelected': 'Ausgewählte Schritte erneut verarbeiten',
  'documentPage.fieldTitle': 'Titel',
  'documentPage.fieldDate': 'Dokumentdatum',
  'documentPage.fieldType': 'Dokumenttyp',
  'documentPage.fieldCorrespondent': 'Korrespondent',
  'documentPage.fieldTags': 'Tags',
  'documentPage.fieldSummary': 'Zusammenfassung',
  'documentPage.fieldOcr': 'OCR-Text',
  'documentPage.retranslate': 'Neu übersetzen',
  'documentPage.ocrView': 'Ansicht des OCR-Texts',
  'documentPage.ocrMarkdown': 'Markdown',
  'documentPage.ocrExpand': 'Vollbild öffnen',
  'documentPage.ocrCollapse': 'Vollbild schließen',
  'documentPage.ocrTranslatedTo': 'OCR-Text übersetzt in {language}',
  'documentPage.translating': 'Wird übersetzt...',
  'documentPage.ocrEditHint':
    'Alles andere wird aus diesem Text abgeleitet, daher ist eine Korrektur hier mehr wert als eine an einem einzelnen Feld. Beim Speichern wird das Dokument für die Suche neu indexiert und seine Passagenvektoren werden zur Neuerstellung eingereiht; die Extraktion wird nicht erneut ausgeführt -- verarbeiten Sie dafür unten erneut, wobei der korrigierte Text gelesen wird, statt OCR erneut auszuführen.',
  'documentPage.sharedReadOnly':
    'Mit Ihnen geteilt, schreibgeschützt. Nur der Eigentümer kann es korrigieren.',
  'documentPage.saving': 'Wird gespeichert...',
  'documentPage.saveCorrections': 'Korrekturen speichern',
  'documentPage.deletedTag': 'Gelöschter Tag',
  'documentPage.noTags': 'Keine Tags.',
  'documentPage.vocabularyError':
    '{error}. Tags, die dieses Dokument bereits trägt, können weiterhin entfernt werden.',
  'documentPage.noVocabulary':
    'Sie haben noch keine Tags. {link}, dann werden sie hier angeboten.',
  'documentPage.createSome': 'Legen Sie welche an',
  'documentPage.addTag': 'Tag hinzufügen',
  'documentPage.related': 'Verwandte Dokumente',
  'documentPage.noRelated': 'Keine verwandten Dokumente.',
  'documentPage.linkRelated': 'Dokument verknüpfen',
  'documentPage.unlink': 'Lösen',
  'documentPage.unlinkRelated': 'Verknüpfung mit {title} lösen',

  'upload.title': 'Hochladen',
  'upload.intro': 'Fügen Sie Ihrer Bibliothek Dokumente hinzu. Wählen Sie unten eine Quelle.',
  'upload.sourcesLabel': 'Upload-Quellen',
  'upload.tabFiles': 'Dateien',
  'upload.tabScan': 'Scannen',
  'upload.tabAmazon': 'Amazon-Bestellungen',
  'upload.tabZip': 'Zip-Archiv',
  'upload.tabSplit': 'Dokumente aufteilen',

  'import.title': 'Import',
  'import.intro': 'Holen Sie Dokumente aus einer anderen Quelle. Wählen Sie unten eine Quelle.',
  'import.sourcesLabel': 'Import-Quellen',
  'import.tabArchive': 'Lemmary-Archiv',

  'admin.title': 'Admin',
  'admin.intro':
    'Konfiguration der ganzen Instanz, ihre Konten und die Wartung der Bibliothek. Gespeicherte Änderungen gelten ohne Neustart.',
  'admin.sectionsLabel': 'Bereiche der Administration',
  'admin.settings': 'Einstellungen',
  'admin.management': 'Verwaltung',
  'admin.maintenance': 'Wartung',

  'settings.aiManaged':
    'KI-Anbieter, Modelle, Zeitlimits und der Worker werden von Ihrem Hosting-Anbieter festgelegt und können hier nicht geändert werden.',
  'settings.sectionsLabel': 'Bereiche der Einstellungen',
  'settings.tabAppearance': 'Darstellung',
  'settings.tabAi': 'KI',
  'settings.tabProcessing': 'Verarbeitung',
  'settings.tabFields': 'Felder',
  'settings.tabRules': 'Regeln',
  'settings.tabWorker': 'Worker',
  'settings.tabDuplicates': 'Duplikate',
  'settings.tabIngest': 'Eingang',
  'settings.tabMcp': 'MCP',

  'settingsIndex.nameRequired': 'Der Anwendungsname ist erforderlich',
  'settingsIndex.accentInvalid': 'Die Akzentfarbe muss ein Hex-Wert wie #6e2620 sein',
  'settingsIndex.title': 'Darstellung',
  'settingsIndex.appName': 'Anwendungsname',
  'settingsIndex.appNameHint':
    'Erscheint in der Kopfzeile und auf der Anmeldeseite und dient als Absendername für E-Mails und in Passkey-Abfragen.',
  'settingsIndex.accent': 'Akzentfarbe',
  'settingsIndex.accentHex': 'Akzentfarbe als Hex-Wert',
  'settingsIndex.reset': 'Zurücksetzen',
  'settingsIndex.accentHint':
    'Färbt das Logo und die Akzente darum herum. Wählen Sie eine Farbe oder fügen Sie einen Hex-Wert wie {accent} ein.',

  'settingsDuplicates.thresholdInvalid':
    'Der Schwellenwert für Beinahe-Duplikate muss zwischen 0 und 1 liegen',
  'settingsMcp.title': 'Agentenzugriff (MCP)',
  'settingsMcp.intro':
    'Über MCP verbundene Agenten können die Dokumente ihres Benutzers immer durchsuchen und lesen. Jeder Schalter unten erlaubt ihnen zusätzlich, das Archiv zu ändern, für die Token aller Benutzer. {link}',
  'settingsMcp.connect':
    'Um einen Agenten zu verbinden, erstellen Sie unter {link} ein Token und kopieren seine Konfiguration.',
  'settingsMcp.accountLink': 'Konto → Agenten',
  'settingsMcp.edit': 'Metadaten bearbeiten',
  'settingsMcp.editHint':
    'Titel, Zusammenfassung, Datum, Dokumenttyp, Korrespondent, Tags und benutzerdefinierte Felder sowie Dokumente als geprüft markieren.',
  'settingsMcp.ocr': 'OCR bearbeiten',
  'settingsMcp.ocrHint':
    'Den OCR-Text eines Dokuments korrigieren, ganz oder durch Ersetzen von Passagen. Die Suche folgt; Metadaten werden nicht neu extrahiert.',
  'settingsMcp.reprocess': 'Dokumente erneut verarbeiten',
  'settingsMcp.reprocessHint':
    'Führt OCR und Extraktion erneut aus. Verursacht KI-Kosten und überschreibt Metadaten, auch manuelle Änderungen.',
  'settingsMcp.upload': 'Dokumente hochladen',
  'settingsMcp.uploadHint': 'Fügt Dateien bis 32 MB hinzu. Jede wird verarbeitet, was KI-Kosten verursacht.',
  'settingsMcp.delete': 'Dokumente löschen',
  'settingsMcp.deleteHint': 'Endgültig: Es gibt keinen Papierkorb und kein Rückgängig.',
  'settingsMcp.tags': 'Tags verwalten',
  'settingsMcp.tagsHint': 'Tags anlegen, umbenennen und löschen.',
  'settingsDuplicates.title': 'Duplikate',
  'settingsDuplicates.enable': 'Beinahe-Duplikate nach der OCR erkennen (bei erneutem Scan)',
  'settingsDuplicates.threshold': 'Schwellenwert für Beinahe-Duplikate (0–1)',
  'settingsDuplicates.hint':
    'Exakte Dateiduplikate (gleiche Prüfsumme) werden beim Hochladen immer abgelehnt. Die Erkennung von Beinahe-Duplikaten vergleicht den OCR-Text und ist standardmäßig aus. Vorhandene Dokumente prüfen Sie unter {link}.',
  'settingsDuplicates.maintenanceLink': 'Wartung',

  'settingsWorker.timeoutInvalid': 'Das Worker-Zeitlimit muss eine positive Zahl sein',
  'settingsWorker.retriesInvalid': 'Die maximalen Wiederholungen des Workers müssen >= 0 sein',
  'settingsWorker.title': 'Worker',
  'settingsWorker.timeout': 'Zeitlimit pro Job (Sekunden)',
  'settingsWorker.maxRetries': 'Maximale Wiederholungen',
  'settingsWorker.cronHint': 'Der Cron-Zeitplan des Workers wird über {env} in {file} gesetzt.',

  'settingsAi.statsEmbedded': '{embedded} von {total} Dokumenten eingebettet',
  'settingsAi.statsDims': { one: '{count} Dimension', other: '{count} Dimensionen' },
  'settingsAi.statsPassages': { one: '{count} Passage', other: '{count} Passagen' },
  'settingsAi.statsQueued': '{count} in der Warteschlange',
  'settingsAi.statsFailed': '{count} fehlgeschlagen',
  'settingsAi.models': 'Modelle',
  'settingsAi.modelsHint': 'Welcher Anbieter und welches Modell jede Aufgabe ausführt. Siehe {link}.',
  'settingsAi.modelsLink': 'Modelle in den Einstellungen zuweisen',
  'settingsAi.ocrHelp':
    'Liest den Text aus hochgeladenen PDFs, Bildern und Scans. Reiner Text, CSV-, Word- und Excel-Dateien werden lokal gelesen und überspringen diesen Schritt. {link}',
  'settingsAi.ocrLink': 'OCR je Anbieter.',
  'settingsAi.general': 'Allgemeine KI',
  'settingsAi.generalHelp':
    'Liest Metadaten aus Dokumenten, beantwortet Fragen bei „KI fragen“, führt die KI-gestützte Suche aus und liest Dokumente für Deep Research.',
  'settingsAi.advanced': 'Erweitert',
  'settingsAi.advancedHelp':
    'Das erweiterte Modell steuert die Denkschleife von Deep Research: wenige teure Aufrufe pro Frage, während alles andere aus vielen günstigen besteht. Leer lassen, um dafür die allgemeine KI zu verwenden. {link}',
  'settingsAi.advancedLink': 'So funktioniert Deep Research.',
  'settingsAi.embeddings': 'Embeddings',
  'settingsAi.embeddingsHelp':
    'Damit findet Deep Search Dokumente nach Bedeutung und nicht nur nach Stichwort – so erreicht eine Frage in einer Sprache auch ein Dokument in einer anderen. Lassen Sie den Anbieter leer, um nur nach Stichworten zu suchen. {costLink} oder {localLink}.',
  'settingsAi.embeddingsCostLink': 'Was Embeddings kosten',
  'settingsAi.embeddingsLocalLink': 'lokal ausführen',
  'settingsAi.webSearch': 'Websuche',
  'settingsAi.webSearchHelp':
    'Damit können Deep Research und „KI fragen“ online nachschlagen, wenn das Archiv keine Antwort hat – etwa einen geänderten Tarif oder die aktuellen Angaben einer Firma. Aus, solange hier kein Anbieter zugewiesen ist, und auch dann in einem Chat aus, bis der Leser sie einschaltet. Jede Abfrage wird vom Anbieter berechnet. {link}',
  'settingsAi.webSearchLink': 'Der Websuche-Anbieter.',

  'settingsFields.title': 'Dokumentfelder',
  'settingsFields.intro':
    'Zusätzliche Felder auf jeder Dokumentseite, etwa eine Rechnungsnummer, ein Betrag oder ein Zahlungsstatus. Die Extraktion füllt leere Felder aus dem jeweiligen Dokument; ein eingetippter Wert bleibt erhalten, außer eine erneute Verarbeitung soll ihn überschreiben. Wird ein Feld gelöscht, werden seine Werte gelöscht.',
  'settingsFields.add': 'Feld hinzufügen',
  'settingsFields.empty': 'Noch keine Felder.',
  'settingsFields.edit': 'Bearbeiten',
  'settingsFields.removeConfirm':
    'Feld „{name}“ löschen? Seine Werte verschwinden aus allen Dokumenten.',
  'settingsFields.addTitle': 'Neues Feld',
  'settingsFields.editTitle': 'Feld bearbeiten',
  'settingsFields.name': 'Name',
  'settingsFields.namePlaceholder': 'z. B. Rechnungsnummer',
  'settingsFields.type': 'Typ',
  'settingsFields.typeText': 'Text',
  'settingsFields.typeNumber': 'Zahl',
  'settingsFields.typeDate': 'Datum',
  'settingsFields.typeChoice': 'Auswahl',
  'settingsFields.typeOption': 'Offene Liste',
  'settingsFields.optionHint':
    'Jeder Benutzer hat eine eigene Werteliste, die die Extraktion wiederverwendet und ergänzt, wie beim Korrespondenten. Benutzer benennen sie unter Mehr → Feldoptionen um und führen sie zusammen.',
  'settingsFields.typeFixed':
    'Steht nach dem Speichern fest: Die Werte des Felds werden in diesem Typ gespeichert.',
  'settingsFields.typeLocked': 'fest: Die Werte werden in diesem Typ gespeichert',
  'settingsFields.hint': 'Hinweis für die Extraktion',
  'settingsFields.hintPlaceholder': 'Optional, z. B. steht neben „Rechnungsnr.“',
  'settingsFields.hintHelp':
    'Name und Hinweis sind Teil des Prompts, mit dem das KI-Modell jedes Dokument liest: Sagen Sie, was das Feld bedeutet und wo es auf dem Dokument steht.',
  'settingsFields.choices': 'Auswahlwerte',
  'settingsFields.choiceN': 'Auswahlwert {n}',
  'settingsFields.removeChoice': 'Wert {name} entfernen',
  'settingsFields.newChoice': 'Neuer Auswahlwert',
  'settingsFields.newChoicePlaceholder': 'Wert eingeben und Enter drücken',
  'settingsFields.addChoice': 'Wert hinzufügen',
  'settingsFields.choicesHelp':
    'Die Extraktion wählt nur aus diesen Werten. Ein umbenannter Wert heißt auf jedem Dokument neu; ein entfernter verschwindet aus den Dokumenten, die ihn tragen.',
  'settingsFields.choicesRemoveConfirm':
    '{names} entfernen? Dokumente mit einem entfernten Wert verlieren ihn.',
  'settingsFields.saving': 'Wird gespeichert…',
  'settingsFields.presets': 'Vorlagen',
  'settingsFields.presetsIntro':
    'Fertige Felder für häufige Arten von Unterlagen. Eine Vorlage legt die Felder an, die es noch nicht gibt; ein Feld gleichen Namens bleibt, wie es ist. Angelegte Felder lassen sich wie jedes andere bearbeiten oder löschen.',
  'settingsFields.presetAdd': { one: '{count} Feld hinzufügen', other: '{count} Felder hinzufügen' },
  'settingsFields.presetAdded': 'Alle hinzugefügt',
  'fieldPresets.invoices': 'Rechnungen',
  'fieldPresets.bookkeeping': 'Buchhaltung (Unternehmen)',
  'fieldPresets.orders': 'Angebote, Aufträge & Lieferscheine',
  'fieldPresets.contracts': 'Verträge & Abos',
  'fieldPresets.insurance': 'Versicherungen',
  'fieldPresets.warranty': 'Käufe & Garantie',
  'fieldPresets.taxes': 'Steuern & Behörden',
  'fieldPresets.payslips': 'Lohn & Gehalt',
  'fieldPresets.bank': 'Kontoauszüge',
  'fieldPresets.invoiceNumber': 'Rechnungsnummer',
  'fieldPresets.invoiceNumberHint':
    'Die Nummer, die der Aussteller der Rechnung gegeben hat, neben „Rechnungsnr.“ oder „Rechnung Nr.“.',
  'fieldPresets.amount': 'Betrag',
  'fieldPresets.amountHint':
    'Der Gesamtbetrag des Dokuments inklusive Steuer (brutto), als reine Zahl ohne Währung.',
  'fieldPresets.dueDate': 'Fällig am',
  'fieldPresets.dueDateHint':
    'Das Datum, bis zu dem zu zahlen ist. Steht nur eine Frist da, etwa „zahlbar innerhalb von 14 Tagen“, ab dem Dokumentdatum rechnen.',
  'fieldPresets.paymentStatus': 'Zahlungsstatus',
  'fieldPresets.paymentStatusHint':
    'Bezahlt, wenn das Dokument sagt, dass der Betrag bezahlt, erhalten oder abgebucht wird; sonst Offen.',
  'fieldPresets.paymentOpen': 'Offen',
  'fieldPresets.paymentPaid': 'Bezahlt',
  'fieldPresets.direction': 'Rechnungsart',
  'fieldPresets.directionHint':
    'Ausgangsrechnung, wenn unser Unternehmen sie einem Kunden gestellt hat; Eingangsrechnung, wenn ein Lieferant sie uns geschickt hat. Hier den Firmennamen nennen, z. B. „Wir sind die Beispiel GmbH.“',
  'fieldPresets.directionIncoming': 'Eingangsrechnung',
  'fieldPresets.directionOutgoing': 'Ausgangsrechnung',
  'fieldPresets.netAmount': 'Nettobetrag',
  'fieldPresets.netAmountHint': 'Der Gesamtbetrag vor Steuer, als reine Zahl ohne Währung.',
  'fieldPresets.vatRate': 'USt.-Satz',
  'fieldPresets.vatRateHint':
    'Der Umsatzsteuersatz in Prozent, z. B. 19 oder 7; bei mehreren der höchste.',
  'fieldPresets.vatAmount': 'USt.-Betrag',
  'fieldPresets.vatAmountHint':
    'Die ausgewiesene Umsatzsteuer insgesamt, als reine Zahl ohne Währung.',
  'fieldPresets.discountUntil': 'Skonto bis',
  'fieldPresets.discountUntilHint':
    'Der letzte Tag, an dem Skonto gilt, z. B. „2 % Skonto bei Zahlung innerhalb von 10 Tagen“, ab dem Dokumentdatum gerechnet.',
  'fieldPresets.customerNumber': 'Kundennummer',
  'fieldPresets.customerNumberHint':
    'Die Kunden- oder Kontonummer, unter der der Aussteller den Empfänger führt.',
  'fieldPresets.quoteNumber': 'Angebotsnummer',
  'fieldPresets.quoteNumberHint':
    'Die Nummer des Angebots oder die des Angebots, auf das sich ein Auftrag oder eine Rechnung bezieht.',
  'fieldPresets.orderNumber': 'Bestellnummer',
  'fieldPresets.orderNumberHint': 'Die Nummer der Bestellung oder Auftragsbestätigung.',
  'fieldPresets.deliveryNoteNumber': 'Lieferscheinnummer',
  'fieldPresets.deliveryNoteNumberHint':
    'Die Nummer des Lieferscheins oder die des Lieferscheins, auf den sich eine Rechnung bezieht.',
  'fieldPresets.validUntil': 'Gültig bis',
  'fieldPresets.validUntilHint':
    'Das Datum, bis zu dem das Dokument gilt, etwa ein Angebot oder eine Vollmacht.',
  'fieldPresets.contractNumber': 'Vertragsnummer',
  'fieldPresets.contractNumberHint':
    'Die Vertrags-, Abo- oder Kontonummer, unter der der Vertrag geführt wird.',
  'fieldPresets.startDate': 'Vertragsbeginn',
  'fieldPresets.startDateHint': 'Das Datum, an dem der Vertrag oder das Abo beginnt.',
  'fieldPresets.endDate': 'Vertragsende',
  'fieldPresets.endDateHint':
    'Das Datum, an dem der Vertrag endet oder sich ohne Kündigung verlängert.',
  'fieldPresets.noticePeriod': 'Kündigungsfrist',
  'fieldPresets.noticePeriodHint':
    'Wie lange vorher gekündigt werden muss, wie gedruckt, z. B. „3 Monate zum Monatsende“.',
  'fieldPresets.monthlyCost': 'Monatliche Kosten',
  'fieldPresets.monthlyCostHint':
    'Der Betrag pro Monat, als reine Zahl; einen Jahresbetrag durch 12 teilen.',
  'fieldPresets.policyNumber': 'Versicherungsnummer',
  'fieldPresets.policyNumberHint': 'Die Versicherungsschein- oder Policennummer.',
  'fieldPresets.premium': 'Beitrag',
  'fieldPresets.premiumHint':
    'Der Beitrag pro Jahr, als reine Zahl; einen Monatsbeitrag mit 12 malnehmen.',
  'fieldPresets.renewalDate': 'Hauptfälligkeit',
  'fieldPresets.renewalDateHint':
    'Das Datum, an dem sich die Versicherung verlängert oder der nächste Beitrag fällig wird.',
  'fieldPresets.warrantyUntil': 'Garantie bis',
  'fieldPresets.warrantyUntilHint':
    'Das Datum, an dem Garantie oder Gewährleistung enden; ist nur eine Dauer angegeben, ab dem Kaufdatum rechnen.',
  'fieldPresets.serialNumber': 'Seriennummer',
  'fieldPresets.serialNumberHint': 'Die Seriennummer oder IMEI des gekauften Geräts.',
  'fieldPresets.taxYear': 'Steuerjahr',
  'fieldPresets.taxYearHint':
    'Das Jahr, für das die Erklärung oder der Bescheid gilt, als vierstellige Zahl.',
  'fieldPresets.taxNumber': 'Steuernummer',
  'fieldPresets.taxNumberHint':
    'Die Steuernummer oder Steuer-ID auf einem Schreiben des Finanzamts oder einer Erklärung.',
  'fieldPresets.fileReference': 'Aktenzeichen',
  'fieldPresets.fileReferenceHint':
    'Das Zeichen, unter dem eine Behörde oder ein Gericht die Sache führt und das in einer Antwort anzugeben ist.',
  'fieldPresets.responseDeadline': 'Frist',
  'fieldPresets.responseDeadlineHint':
    'Der letzte Tag für Antwort, Einspruch, Widerspruch oder Zahlung, wie das Schreiben ihn setzt.',
  'fieldPresets.employee': 'Mitarbeiter',
  'fieldPresets.employeeHint': 'Der vollständige Name der Person, für die die Abrechnung ist.',
  'fieldPresets.payPeriod': 'Abrechnungsmonat',
  'fieldPresets.payPeriodHint': 'Der Monat, für den abgerechnet wird, geschrieben JJJJ-MM.',
  'fieldPresets.grossPay': 'Bruttolohn',
  'fieldPresets.grossPayHint':
    'Das Gesamtbrutto des Abrechnungszeitraums, als reine Zahl ohne Währung.',
  'fieldPresets.netPay': 'Auszahlungsbetrag',
  'fieldPresets.netPayHint':
    'Der für den Zeitraum ausgezahlte Betrag, als reine Zahl ohne Währung.',
  'fieldPresets.iban': 'IBAN',
  'fieldPresets.ibanHint': 'Die IBAN des Kontos, zu dem der Auszug gehört, ohne Leerzeichen.',
  'fieldPresets.statementNumber': 'Auszugsnummer',
  'fieldPresets.statementNumberHint': 'Die Nummer des Kontoauszugs, z. B. „5/2026“.',
  'fieldPresets.closingBalance': 'Neuer Kontostand',
  'fieldPresets.closingBalanceHint':
    'Der neue Saldo am Ende des Auszugs, als reine Zahl; negativ bei Überziehung.',
  'fieldPresets.currency': 'Währung',
  'fieldPresets.currencyHint':
    'Die Währung der Beträge, als dreistelliger ISO-Code wie EUR, USD oder CHF.',
  'fieldPresets.leases': 'Miete & Immobilien',
  'fieldPresets.legalCases': 'Rechtsstreit & Gericht',
  'fieldPresets.deeds': 'Vollmachten & Notarurkunden',
  'fieldPresets.propertyAddress': 'Objektadresse',
  'fieldPresets.propertyAddressHint':
    'Die Anschrift der gemieteten oder eigenen Immobilie: Straße, Hausnummer und Ort.',
  'fieldPresets.baseRent': 'Kaltmiete',
  'fieldPresets.baseRentHint':
    'Die monatliche Miete ohne Nebenkosten, als reine Zahl ohne Währung.',
  'fieldPresets.serviceCharges': 'Nebenkosten',
  'fieldPresets.serviceChargesHint':
    'Die monatliche Vorauszahlung für Neben- und Betriebskosten, als reine Zahl ohne Währung.',
  'fieldPresets.deposit': 'Kaution',
  'fieldPresets.depositHint': 'Die Mietkaution, als reine Zahl ohne Währung.',
  'fieldPresets.court': 'Gericht',
  'fieldPresets.courtHint':
    'Das Gericht oder die Schlichtungsstelle, die den Fall führt, wie im Dokument genannt.',
  'fieldPresets.opposingParty': 'Gegenpartei',
  'fieldPresets.opposingPartyHint':
    'Der Name der Partei auf der anderen Seite des Verfahrens oder Streits.',
  'fieldPresets.hearingDate': 'Verhandlungstermin',
  'fieldPresets.hearingDateHint':
    'Das Datum des nächsten Gerichtstermins, den das Dokument festsetzt.',
  'fieldPresets.amountInDispute': 'Streitwert',
  'fieldPresets.amountInDisputeHint':
    'Der Streitwert oder die geforderte Summe, als reine Zahl ohne Währung.',
  'fieldPresets.deedNumber': 'Urkundennummer',
  'fieldPresets.deedNumberHint':
    'Die Nummer, unter der der Notar die Urkunde in seiner Urkundenrolle führt (UR-Nr.).',
  'fieldPresets.grantor': 'Vollmachtgeber',
  'fieldPresets.grantorHint':
    'Der vollständige Name der Person, die die Vollmacht erteilt oder die Erklärung abgibt.',
  'fieldPresets.agent': 'Bevollmächtigter',
  'fieldPresets.agentHint': 'Der vollständige Name der Person, der die Vollmacht erteilt wird.',
  'settingsProcessing.ocrTimeoutInvalid': 'Das OCR-Zeitlimit muss eine positive Zahl sein',
  'settingsProcessing.aiTimeoutInvalid': 'Das KI-Zeitlimit muss eine positive Zahl sein',
  'settingsProcessing.title': 'Verarbeitung',
  'settingsProcessing.alwaysReview': 'Neue Dokumente immer prüfen lassen',
  'settingsProcessing.alwaysReviewHint':
    'Jedes Dokument, für das die KI Metadaten extrahiert, wartet im Posteingang, egal wie sicher die Extraktion war – erneut verarbeitete Dokumente eingeschlossen. Nichts wird ohne Ihre Zustimmung abgeschlossen. Ist die Option aus, landen dort nur unsichere Extraktionen und mögliche Duplikate. Solange ein Dokument wartet, kann die KI auch neue Tags vorschlagen; wer einen annimmt, legt den Tag an.',
  'settingsProcessing.ocrTimeout': 'OCR-Zeitlimit (Sekunden)',
  'settingsProcessing.ocrTimeoutHint':
    'Wie lange ein einzelner OCR-Aufruf dauern darf, bevor der Schritt fehlschlägt.',
  'settingsProcessing.ocrPageMode': 'PDFs für OCR aufteilen',
  'settingsProcessing.ocrPageModeAuto': 'Automatisch: nur bei Ablehnung',
  'settingsProcessing.ocrPageModeAlways': 'Immer: eine Seite pro Anfrage',
  'settingsProcessing.ocrPageModeOff': 'Nie',
  'settingsProcessing.ocrPageModeHint':
    'Manche Anbieter lehnen ein langes PDF als zu groß oder über ihrem Ratenlimit ab (429 Too Many Requests). Automatisch schickt es zuerst ganz und, falls abgelehnt, in Hälften bis hinunter zu einzelnen Seiten, eine Anfrage nach der anderen. Das OCR-Zeitlimit gilt pro Anfrage.',
  'settingsProcessing.aiTimeout': 'KI-Zeitlimit (Sekunden)',
  'settingsProcessing.aiTimeoutHint':
    'Wie lange eine Extraktions-, Chat-, Such- oder Aufteilungsanfrage dauern darf.',
  'settingsProcessing.resultLanguage': 'Ergebnissprache (ISO 639-1)',
  'settingsProcessing.resultLanguagePlaceholder': 'z. B. de',
  'settingsProcessing.resultLanguageHint':
    'Schreibt Titel, Zusammenfassung, Typ und Korrespondent in dieser Sprache, gleich in welcher Sprache das Dokument verfasst ist. Tags sind ausgenommen: Sie stammen aus Ihrer eigenen Liste, in welcher Sprache Sie diese auch geschrieben haben. Leer lassen, um die Sprache des Dokuments selbst zu behalten.',
  'settingsProcessing.deepSearchLanguages': 'Sprachen für Deep Search',
  'settingsProcessing.deepSearchLanguagesPlaceholder': 'z. B. de,en,uk',
  'settingsProcessing.deepSearchLanguagesEmbeddingHint':
    'Mit einem konfigurierten Embedding-Modell erreicht eine Suche bereits Dokumente in jeder Sprache; diese Liste wird nur verwendet, wenn Deep Search auf die Stichwortsuche zurückfällt.',
  'settingsProcessing.deepSearchLanguagesHint':
    'Sprachen, in die Deep Search Stichwörter übersetzt, damit eine englische Frage auch eine deutsche Rechnung findet. Leer lassen, um nur in der Sprache der Frage zu suchen.',
  'settingsProcessing.extractionRules': 'Zusätzliche Extraktionsregeln',
  'settingsProcessing.extractionRulesPlaceholder':
    'z. B. Behandle „Invoice“ als Dokumenttyp Rechnung.\nVersieh jedes Versicherungsdokument mit der Policennummer als Tag.',
  'settingsProcessing.extractionRulesHint':
    'Ihre eigenen Anweisungen, ergänzt im Prompt, der die Metadaten aus einem Dokument liest – hauseigene Konventionen für Titel, Typen, Korrespondenten oder Tags. Sie ändern nicht, welche Felder gespeichert werden. Gilt für Dokumente, die ab jetzt verarbeitet oder erneut verarbeitet werden; leer lassen für den eingebauten Prompt allein.',
  'settingsProcessing.scheduleTitle': 'Verarbeitungszeiten',
  'settingsProcessing.scheduleHint':
    'Für einen KI-Server, der nicht rund um die Uhr läuft. Sind beide Optionen aktiv, wird nur verarbeitet, wenn beide es zulassen, und Uploads warten bis dahin in der Warteschlange. Ein Dokument, das gerade verarbeitet wird, läuft zu Ende; eines, das abbricht, weil der Server wegfällt, kommt zurück in die Warteschlange.',
  'settingsProcessing.windowEnabled': 'Nur zu festgelegten Zeiten verarbeiten',
  'settingsProcessing.windowHint':
    'Täglich zwischen Start- und Endzeit. Liegt der Start nach dem Ende, reicht das Fenster über Mitternacht, etwa 22:00 bis 07:00.',
  'settingsProcessing.windowStart': 'Von',
  'settingsProcessing.windowEnd': 'Bis',
  'settingsProcessing.timezone': 'Zeitzone',
  'settingsProcessing.pingEnabled': 'Nur verarbeiten, solange der KI-Server antwortet',
  'settingsProcessing.pingHint':
    'Solange Dokumente warten, werden die Adressen der Anbieter für OCR, Allgemeine KI und Embeddings einmal pro Minute geprüft. Jede Antwort zählt, außer 502, 503 oder 504 von einem Proxy vor einem ausgeschalteten Server.',

  'settingsIngest.everyDay': 'täglich',
  'settingsIngest.everyHour': 'stündlich',
  'settingsIngest.everyHours': { one: 'jede {count} Stunde', other: 'alle {count} Stunden' },
  'settingsIngest.everyMinute': 'jede Minute',
  'settingsIngest.everyMinutes': { one: 'jede {count} Minute', other: 'alle {count} Minuten' },
  'settingsIngest.typeImages': 'Bilder',
  'settingsIngest.typeText': 'Text (TXT, CSV)',
  'settingsIngest.title': 'Eingang',
  'settingsIngest.owner': 'Eigentümer',
  'settingsIngest.ownerDefault': 'Standard (erstes Administratorkonto)',
  'settingsIngest.ownerHint': 'Das Konto, dem jedes eingelesene Dokument gehört.',
  'settingsIngest.scanEvery': 'Scanintervall',
  'settingsIngest.scanHint':
    'Dateien, die in den letzten 30 Sekunden geändert wurden, warten auf den nächsten Scan, damit nichts halb geschrieben übernommen wird.',
  'settingsIngest.folder': 'Ordner',
  'settingsIngest.folderHint':
    'Dateien, die im eingebundenen Ordner abgelegt werden, werden beim nächsten Scan zu Dokumenten. Unterordner werden zu Tags, sodass {path} mit den Tags Taxes und 2024 ankommt.',
  'settingsIngest.deleteOriginal': 'Originaldatei nach dem Einlesen löschen',
  'settingsIngest.deleteOriginalHint':
    'Aus: Dateien bleiben, wo sie sind, und jede wird einmal importiert, auch wenn ihr Dokument später gelöscht wird; eine Änderung der Datei importiert sie erneut. Ein: Die Datei wird entfernt, sobald ihr Dokument existiert, und ein Duplikat wird ebenfalls entfernt.',
  'settingsIngest.mailbox': 'Postfach',
  'settingsIngest.mailboxHint':
    'Jeder Anhang eines unten gewählten Typs in E-Mails, die im Ordner eingehen, wird beim nächsten Scan zu einem Dokument. In den E-Mail-Text eingebettete Bilder wie Logos und Symbole nie. E-Mails ohne Anhang bleiben unberührt. Lassen Sie den Server leer, um dies auszuschalten.',
  'settingsIngest.mailboxSince':
    'E-Mails, die vor {date} eingegangen sind, werden nicht gescannt; die Wartung holt sie nach Datum nach.',
  'settingsIngest.imapServer': 'IMAP-Server',
  'settingsIngest.security': 'Sicherheit',
  'settingsIngest.securityTls': 'TLS (Port 993)',
  'settingsIngest.securityStarttls': 'STARTTLS (Port 143)',
  'settingsIngest.username': 'Benutzername',
  'settingsIngest.password': 'Passwort',
  'settingsIngest.passwordUnchanged': 'Unverändert',
  'settingsIngest.afterImport': 'Nach dem Import',
  'settingsIngest.afterKeep': 'Nachricht behalten',
  'settingsIngest.afterMove': 'Nachricht in einen anderen Ordner verschieben',
  'settingsIngest.afterDelete': 'Nachricht löschen',
  'settingsIngest.moveFolder': 'Verschieben nach Ordner',
  'settingsIngest.importTypes': 'Importieren',
  'settingsIngest.keptHint':
    'Behaltene Nachrichten werden einmal importiert, auch wenn ihre Dokumente später gelöscht werden. Eine Nachricht mit einem abgelehnten Anhang oder einem nicht angehakten Typ wird nie verschoben oder gelöscht.',

  'managementUsers.email': 'E-Mail',
  'managementUsers.name': 'Name',
  'managementUsers.password': 'Passwort',
  'managementUsers.newPassword': 'Neues Passwort',
  'managementUsers.keepPassword': 'Lassen Sie das Passwort leer, um das aktuelle zu behalten.',
  'managementUsers.passwordHint': 'Mindestens 8 Zeichen.',
  'managementUsers.admin': 'Admin',
  'managementUsers.failed': 'Etwas ist schiefgelaufen',
  'managementUsers.added': '{email} hinzugefügt.',
  'managementUsers.saved': '{email} gespeichert.',
  'managementUsers.deleteConfirm':
    '{email} löschen?\n\nDokumente, Tags, Freigaben und Passkeys dieses Kontos werden mit gelöscht. Dies kann nicht rückgängig gemacht werden.',
  'managementUsers.deleted': '{email} gelöscht.',
  'managementUsers.accounts': 'Konten',
  'managementUsers.loading': 'Wird geladen...',
  'managementUsers.adminHint': 'Administratorkonten werden im PocketBase-Dashboard verwaltet.',
  'managementUsers.seatsExhausted':
    'Diese Instanz hat ihr Kontolimit erreicht. Löschen Sie ein Konto, um ein weiteres hinzuzufügen.',
  'managementUsers.addTitle': 'Benutzer hinzufügen',
  'managementUsers.addHint':
    'Das Konto kann sich sofort anmelden. Es sieht nur seine eigenen Dokumente und die mit ihm geteilten.',
  'managementUsers.add': 'Benutzer hinzufügen',

  'account.signedInAs': 'Angemeldet als',
  'account.admin': 'Admin',
  'account.passkeyName': 'Name des Passkeys',
  'account.passkeyDates': 'Hinzugefügt {created} · Zuletzt verwendet {used}',
  'account.rename': 'Umbenennen',
  'account.passkeyAdded': '„{name}“ hinzugefügt.',
  'account.addFailed': 'Der Passkey konnte nicht hinzugefügt werden',
  'account.renameFailed': 'Der Passkey konnte nicht umbenannt werden',
  'account.removeLastConfirm':
    '„{name}“ entfernen? Das ist Ihr letzter Passkey – danach benötigen Sie Ihre E-Mail-Adresse und Ihr Passwort (oder einen Anmeldeanbieter).',
  'account.removeConfirm': '„{name}“ entfernen?',
  'account.passkeyRemoved': '„{name}“ entfernt.',
  'account.removeFailed': 'Der Passkey konnte nicht entfernt werden',
  'account.passkeys': 'Passkeys',
  'account.passkeysHint':
    'Melden Sie sich mit Fingerabdruck, Gesicht oder Geräte-PIN statt mit einem Passwort an. Legen Sie pro Gerät einen an, damit Sie ein verlorenes Telefon nicht aussperrt.',
  'account.noPasskeys': 'Noch keine Passkeys.',
  'account.addPasskey': 'Passkey hinzufügen',
  'account.name': 'Name',
  'account.nameHint': 'Etwas, das Sie wiedererkennen, etwa den Gerätenamen.',
  'account.waiting': 'Warten auf Ihr Gerät...',
  'account.createPasskey': 'Passkey erstellen',
  'account.tokenFailed': 'Das Token konnte nicht erstellt werden',
  'account.copyFailed':
    'Kopieren nicht möglich; markieren Sie den Text und kopieren Sie ihn selbst.',
  'account.agents': 'Agenten',
  'account.agentsHint':
    'Lassen Sie Claude Code, Cursor oder einen anderen Agenten dieses Archiv direkt über MCP durchsuchen und lesen. Der Agent sieht nur Ihre Dokumente und ändert sie nur so weit, wie ein Admin es unter Einstellungen → MCP erlaubt. {link}',
  'account.mcpLink': 'Mehr über die Werkzeuge, die er erhält.',
  'account.mcpOff':
    'Der MCP-Endpunkt ist auf dieser Instanz ausgeschaltet ({env}). Ein Administrator kann ihn wieder einschalten.',
  'account.createAnotherToken': 'Weiteres Token erstellen',
  'account.createToken': 'Token erstellen',
  'account.tokenShown': 'Wird nur einmal angezeigt, kopieren Sie es jetzt. Es meldet nirgends sonst an und gilt, bis Sie es unten widerrufen.',
  'account.tokenHint': 'Erstellt ein Token, das nur den MCP-Endpunkt öffnet, und setzt es in das Snippet unten ein.',
  'account.agent': 'Agent',
  'account.copied': 'Kopiert',
  'account.copy': 'Kopieren',
  'account.replaceToken': 'Ersetzen Sie {token} durch ein Token oder erstellen Sie oben eines.',
  'account.paperlessApps': 'Paperless-ngx-Apps',
  'account.paperlessAppsHint':
    'Apps für Paperless-ngx wie Paperparrot oder swift-paperless können sich mit einem Token statt mit einem Passwort anmelden. Geben Sie {url} als Server ein und fügen Sie das Token ein. {link}',
  'account.paperlessLink': 'Was über diese Apps funktioniert.',
  'account.paperlessTokenHint': 'Erstellt ein Token, das nur die Paperless-ngx-API öffnet.',
  'account.activeTokens': 'Aktive Tokens',
  'account.revoke': 'Widerrufen',
  'account.revokeTokenConfirm': '„{name}“ widerrufen? Was es nutzt, funktioniert dann nicht mehr.',
  'account.password': 'Passwort',
  'account.passwordHint':
    'Eine Änderung meldet Sie auf Ihren anderen Geräten ab. Tokens für Agenten und Paperless-ngx-Apps bleiben gültig; widerrufen Sie sie unter Agenten oder Paperless-ngx-Apps. Dieser Tab bleibt angemeldet.',
  'account.currentPassword': 'Aktuelles Passwort',
  'account.newPassword': 'Neues Passwort',
  'account.confirmPassword': 'Neues Passwort wiederholen',
  'account.changePassword': 'Passwort ändern',
  'account.passwordChanged': 'Passwort geändert. Ihre anderen Geräte sind abgemeldet.',
  'account.passwordMismatch': 'Die neuen Passwörter stimmen nicht überein.',
  'account.passwordWrong': 'Das aktuelle Passwort ist falsch.',
  'account.passwordRejected': 'Das neue Passwort wurde abgelehnt; verwenden Sie mindestens 8 Zeichen.',
  'account.passwordFailed': 'Das Passwort konnte nicht geändert werden.',
  'account.sharing': "Freigaben",
  'librarySharing.description': "Teile alle eigenen Dokumente, auch die, die du künftig hinzufügst.",
  'librarySharing.permissions': "Nur Lesezugriff: Empfänger können Dokumente ansehen und herunterladen.",
  'librarySharing.empty': "Deine Bibliothek ist mit niemandem geteilt.",
  'librarySharing.revokeHint': "Beim Entfernen des Bibliothekszugriffs bleiben einzeln geteilte Dokumente weiterhin freigegeben.",
  'librarySharing.inherited': "Zugriff über Konto → Freigaben",
  'librarySharing.manage': "Verwalte den Bibliothekszugriff unter Konto → Freigaben.",
  'account.title': 'Konto',
  'account.intro': 'Wie Sie und Ihre Agenten sich bei diesem Archiv anmelden.',

  'account.profile': 'Profil',
  'account.sectionsLabel': 'Bereiche des Kontos',
  'account.preferences': 'Präferenzen',
  'account.cardLayout': 'Dokumentkarten',
  'account.cardLayoutSummary': 'Zusammenfassung',
  'account.cardLayoutPreview': 'Vorschaubild (wie paperless-ngx)',
  'account.cardLayoutHint':
    'Was eine Karte in der Dokumentliste unter ihrem Titel zeigt. PDFs und Bilder zeigen ihre erste Seite; andere Dateien behalten ihre Zusammenfassung.',
  'account.documentSort': 'Standard-Sortierung der Dokumente',
  'account.documentSortHint':
    'So wird die Dokumentliste sortiert, bis Sie dort eine andere Reihenfolge wählen. Eine Suche bleibt nach Relevanz geordnet.',
  'account.preferencesFailed': 'Die Präferenz konnte nicht gespeichert werden.',
  'account.languageHint':
    'Wird in Ihrem Konto gespeichert, gilt also auf jedem Gerät, und auch für die Meldungen des Servers. Nach der Anmeldung ersetzt sie die Sprache der Anmeldeseite.',
  'importNgx.preserveLabel': 'Metadaten aus Paperless-ngx behalten',
  'importNgx.preserveDescription':
    'Titel, Tags, Korrespondent, Dokumenttyp, Datum und OCR-Text importieren. Vorschau und Duplikaterkennung laufen trotzdem; die KI überschreibt keine Metadaten.',
  'importNgx.reprocessLabel': 'Nur Dateien importieren und erneut verarbeiten',
  'importNgx.reprocessDescription':
    'Nur die Originaldateien importieren und dann die vollständige OCR- und KI-Verarbeitung ausführen, als wären sie neu hochgeladen.',
  'importNgx.required': 'URL und API-Schlüssel sind erforderlich',
  'importNgx.failed': 'Import fehlgeschlagen',
  'importNgx.title': 'Aus Paperless-ngx importieren',
  'importNgx.intro':
    'Holen Sie Dokumente aus einer bestehenden Paperless-ngx-Instanz über deren URL und API-Token. Das Token gehört zu einem bestimmten ngx-Benutzer; importierte Dokumente werden Ihrem Konto hinzugefügt. Wählen Sie, ob die Metadaten übernommen oder die Dateien per OCR und KI neu verarbeitet werden. Der API-Schlüssel wird nicht gespeichert.',
  'importNgx.url': 'Paperless-ngx-URL',
  'importNgx.apiKey': 'API-Schlüssel',
  'importNgx.apiKeyPlaceholder': 'Token aus dem Paperless-ngx-Profil',
  'importNgx.mode': 'Importmodus',
  'importNgx.importing': 'Wird importiert…',
  'importNgx.start': 'Import starten',
  'importNgx.finished': 'Import abgeschlossen',
  'importNgx.imported': 'Importiert: {count}',
  'importNgx.skippedDuplicates': 'Übersprungene Duplikate: {count}',
  'importNgx.failedCount': 'Fehlgeschlagen: {count}',
  'importNgx.tagsUpserted': 'Tags angelegt oder aktualisiert: {count}',
  'importNgx.correspondentsUpserted': 'Korrespondenten angelegt oder aktualisiert: {count}',
  'importNgx.typesUpserted': 'Dokumenttypen angelegt oder aktualisiert: {count}',
  'importNgx.errors': 'Fehler',

  'importPapra.preserveLabel': 'Metadaten aus Papra behalten',
  'importPapra.preserveDescription':
    'Name, Tags, Dokumentdatum und extrahierten Text importieren. Vorschau und Duplikaterkennung laufen trotzdem; die KI-Metadatenextraktion wird übersprungen, Korrespondent und Dokumenttyp bleiben also leer.',
  'importPapra.title': 'Aus Papra importieren',
  'importPapra.intro':
    'Holen Sie Dokumente aus einer Papra-Instanz über deren URL und einen API-Schlüssel mit den Berechtigungen organizations:read und documents:read. Dokumente aus jeder Organisation, die der Schlüssel lesen darf, werden Ihrem Konto hinzugefügt. Wählen Sie, ob die Metadaten übernommen oder die Dateien per OCR und KI neu verarbeitet werden. Der API-Schlüssel wird nicht gespeichert.',
  'importPapra.url': 'Papra-URL',
  'importPapra.apiKeyPlaceholder': 'API-Schlüssel aus den Papra-Einstellungen',

  'importArchive.restoreLabel': 'Archiv unverändert wiederherstellen',
  'importArchive.restoreDescription':
    'Titel, Tags, Korrespondenten, Dokumenttypen, Daten, OCR-Text und Vorschaubilder genau so zurückholen, wie das Archiv sie enthält. Wiederhergestellte Dokumente werden gar nicht verarbeitet; nichts wird an die OCR oder den KI-Anbieter gesendet.',
  'importArchive.reprocessLabel': 'Nur die Dateien importieren und erneut verarbeiten',
  'importArchive.reprocessDescription':
    'Die Metadaten im Archiv ignorieren und die vollständige OCR- und KI-Verarbeitung ausführen, als wäre jede Datei gerade hochgeladen worden.',
  'importArchive.statusMissing': 'Fehlt',
  'importArchive.statusTooLarge': 'Zu groß',
  'importArchive.statusDuplicate': 'Duplikat',
  'importArchive.readFailed': 'Das Archiv konnte nicht gelesen werden',
  'importArchive.failed': 'Import fehlgeschlagen',
  'importArchive.title': 'Lemmary-Archiv wiederherstellen',
  'importArchive.intro':
    'Stellen Sie eine Sicherung wieder her, die Sie unter {link} heruntergeladen haben, auf dieser oder einer anderen Instanz. Dokumente, die bereits in Ihrer Bibliothek sind, werden übersprungen; dasselbe Archiv zweimal wiederherzustellen ist also sicher.',
  'importArchive.exportLink': 'Export',
  'importArchive.reading': 'Archiv wird gelesen…',
  'importArchive.choose': 'Lemmary-Archiv wählen (.zip)',
  'importArchive.nothingYet': 'Noch wird nichts importiert',
  'importArchive.defaultName': 'Lemmary-Archiv',
  'importArchive.found': {
    one: '{count} Dokument gefunden: {importable} neu',
    other: '{count} Dokumente gefunden: {importable} neu',
  },
  'importArchive.foundDuplicates': ', {count} bereits in Ihrer Bibliothek',
  'importArchive.foundOversized': ', {count} zu groß',
  'importArchive.foundMissing': ', {count} fehlen im Archiv',
  'importArchive.taxonomyRestored': {
    one: '{count} Tag, Korrespondent oder Dokumenttyp wird mit wiederhergestellt.',
    other: '{count} Tags, Korrespondenten und Dokumenttypen werden mit wiederhergestellt.',
  },
  'importArchive.ignored': {
    one: '{count} weiterer Eintrag ignoriert.',
    other: '{count} weitere Einträge ignoriert.',
  },
  'importArchive.withoutMetadata': {
    one: 'Das Archiv enthält keine Metadaten für {count} Dokument; es wird daher wie ein neuer Upload verarbeitet statt wiederhergestellt.',
    other:
      'Das Archiv enthält keine Metadaten für {count} Dokumente; sie werden daher wie ein neuer Upload verarbeitet statt wiederhergestellt.',
  },
  'importArchive.noManifest':
    'Dieses Archiv ist älter als das Sicherungsmanifest und wird daher nur anhand der Dateinamen gelesen. Tags, die kein Dokument verwendet, lassen sich daraus nicht wiederherstellen.',
  'importArchive.mode': 'Importmodus',
  'importArchive.allPresent': 'Jedes Dokument in diesem Archiv ist bereits in Ihrer Bibliothek.',
  'importArchive.taxonomyStill':
    'Die Wiederherstellung bringt trotzdem seine Tags, Korrespondenten und Dokumenttypen zurück.',
  'importArchive.restoreTaxonomy': {
    one: '{count} Tag, Korrespondent oder Dokumenttyp wiederherstellen',
    other: '{count} Tags, Korrespondenten und Dokumenttypen wiederherstellen',
  },
  'importArchive.importDocuments': {
    one: '{count} Dokument importieren',
    other: '{count} Dokumente importieren',
  },
  'importArchive.progress': '{done} von {total} wird importiert…',
  'importArchive.restoringNote':
    'Wiederhergestellte Dokumente kommen direkt in Ihre Bibliothek; nichts wird an die OCR oder den KI-Anbieter gesendet.',
  'importArchive.importingNote':
    'Importierte Dokumente werden für die OCR- und KI-Verarbeitung eingereiht.',
  'importArchive.imported': {
    one: '{count} Dokument importiert.',
    other: '{count} Dokumente importiert.',
  },
  'importArchive.duplicatesIgnored': {
    one: '{count} Duplikat ignoriert.',
    other: '{count} Duplikate ignoriert.',
  },
  'importArchive.oversizedSkipped': {
    one: '{count} Datei als zu groß übersprungen.',
    other: '{count} Dateien als zu groß übersprungen.',
  },
  'importArchive.tagsCreated': { one: '{count} Tag angelegt.', other: '{count} Tags angelegt.' },
  'importArchive.correspondentsCreated': {
    one: '{count} Korrespondent angelegt.',
    other: '{count} Korrespondenten angelegt.',
  },
  'importArchive.typesCreated': {
    one: '{count} Dokumenttyp angelegt.',
    other: '{count} Dokumenttypen angelegt.',
  },
  'importArchive.documentsFailed': {
    one: '{count} Dokument fehlgeschlagen.',
    other: '{count} Dokumente fehlgeschlagen.',
  },

  'uploadIndex.formats': 'PDF, JPEG, PNG, WebP, reiner Text, CSV, Word (.docx) oder Excel (.xlsx)',
  'uploadIndex.unsupportedOne': 'Nicht unterstützter Dateityp ({types}). Verwenden Sie {formats}.',
  'uploadIndex.unsupportedMany':
    'Nicht unterstützte Dateitypen ({types}). Verwenden Sie {formats}.',
  'uploadIndex.chooseAtLeastOne': 'Wählen Sie mindestens eine Datei zum Hochladen.',
  'uploadIndex.uploadedOf': '{uploaded} von {total} Dateien hochgeladen.',
  'uploadIndex.outOfRoomMore': {
    one: 'Auf dieser Instanz ist kein Platz mehr, daher wurde {count} weitere nicht versucht.',
    other: 'Auf dieser Instanz ist kein Platz mehr, daher wurden {count} weitere nicht versucht.',
  },
  'uploadIndex.outOfRoom': 'Auf dieser Instanz ist kein Platz mehr.',
  'uploadIndex.failedCount': '{count} fehlgeschlagen.',
  'uploadIndex.chooseFiles': 'Dateien wählen',
  'uploadIndex.filesSelected': {
    one: '{count} Datei ausgewählt',
    other: '{count} Dateien ausgewählt',
  },
  'uploadIndex.title': 'Dokumente hochladen',
  'uploadIndex.supported': 'Unterstützte Formate: {formats}.',
  'uploadIndex.readingFolder': 'Ordner wird gelesen…',
  'uploadIndex.dropHint': 'oder Dateien und Ordner hierher ziehen',
  'uploadIndex.chooseFolder': 'Stattdessen einen Ordner wählen',
  'uploadIndex.clearOne': 'Datei entfernen',
  'uploadIndex.clearAll': 'Alle {count} entfernen',
  'uploadIndex.openExisting': 'Vorhandenes Dokument öffnen',
  'uploadIndex.removeFile': '{name} entfernen',
  'uploadIndex.zipRejected':
    'Das ist ein Zip-Archiv. {link}, um zu sehen, was es enthält, bevor etwas importiert wird.',
  'uploadIndex.zipLink': 'Importieren Sie es im Tab Zip-Archiv',
  'uploadIndex.uploadingOf': '{index} von {total} wird hochgeladen...',
  'uploadIndex.uploading': 'Wird hochgeladen...',
  'uploadIndex.submit': 'Hochladen und verarbeiten',

  'uploadScan.findFailed': 'Die Suche nach Scannern ist fehlgeschlagen',
  'uploadScan.addressRequired': 'Geben Sie die Adresse des Scanners ein oder suchen Sie danach.',
  'uploadScan.scanFailed': 'Der Scan ist fehlgeschlagen',
  'uploadScan.saveFailed': 'Der Scan konnte nicht gespeichert werden',
  'uploadScan.title': 'Scannen',
  'uploadScan.intro':
    'Scannen Sie direkt von einem Netzwerkscanner in Ihrem lokalen Netz – ohne Treiber, ohne Computer dazwischen. Scannen Sie so viele Seiten, wie das Dokument hat, und fügen Sie sie dann als ein Dokument hinzu.',
  'uploadScan.docsLink': 'Wie Ihr Scanner gefunden wird',
  'uploadScan.scanner': 'Scanner',
  'uploadScan.searching': 'Wird gesucht…',
  'uploadScan.find': 'Scanner suchen',
  'uploadScan.foundNothingOn': 'Nichts gefunden in {cidr} und über mDNS.',
  'uploadScan.foundNothing': 'Nichts gefunden über mDNS.',
  'uploadScan.foundOn': '{count} gefunden in {cidr} und über mDNS.',
  'uploadScan.found': '{count} gefunden über mDNS.',
  'uploadScan.tryAnother': 'Versuchen Sie einen anderen Bereich oder geben Sie die Adresse oben ein.',
  'uploadScan.ranges': 'Bereiche',
  'uploadScan.searchAgain': 'Erneut suchen',
  'uploadScan.source': 'Quelle',
  'uploadScan.glass': 'Glas',
  'uploadScan.glassHint': 'Eine Seite nach der anderen',
  'uploadScan.feeder': 'Einzug',
  'uploadScan.feederHint': 'Alle Blätter im Fach',
  'uploadScan.scanning': 'Wird gescannt…',
  'uploadScan.scanAnother': 'Weitere Seite scannen',
  'uploadScan.scan': 'Scannen',
  'uploadScan.feederWait': 'Alle Blätter im Fach werden eingezogen. Das dauert eine Weile.',
  'uploadScan.glassWait': 'Eine Seite mit 300 dpi dauert etwa eine halbe Minute.',
  'uploadScan.soFar': 'Bisher gescannt: {pages}.',
  'uploadScan.previewLabel': 'Das bisher gescannte Dokument',
  'uploadScan.adding': 'Wird hinzugefügt…',
  'uploadScan.add': 'Zur Bibliothek hinzufügen',
  'uploadScan.discard': 'Verwerfen',
  'uploadScan.added':
    'Zur Bibliothek hinzugefügt und für die OCR- und KI-Verarbeitung eingereiht.',
  'uploadScan.openInbox': 'Posteingang öffnen',
  'uploadScan.openDocuments': 'Dokumente öffnen',

  'uploadSplit.notPdf':
    'Wählen Sie ein PDF. Andere Formate können im Tab Dateien hochgeladen werden.',
  'uploadSplit.readFailed': 'Das PDF konnte nicht gelesen werden',
  'uploadSplit.proposed': {
    one: '{count} Dokument vorgeschlagen. Passen Sie die Schnitte an, falls sie nicht stimmen.',
    other: '{count} Dokumente vorgeschlagen. Passen Sie die Schnitte an, falls sie nicht stimmen.',
  },
  'uploadSplit.proposedOcr': {
    one: '{count} Dokument vorgeschlagen, per OCR gelesen. Passen Sie die Schnitte an, falls sie nicht stimmen.',
    other:
      '{count} Dokumente vorgeschlagen, per OCR gelesen. Passen Sie die Schnitte an, falls sie nicht stimmen.',
  },
  'uploadSplit.detectFailed': 'Erkennung fehlgeschlagen',
  'uploadSplit.splitFailed': 'Aufteilen fehlgeschlagen',
  'uploadSplit.title': 'Dokumente aufteilen',
  'uploadSplit.intro':
    'Laden Sie ein PDF hoch, das mehrere zusammengefügte Dokumente enthält, und teilen Sie es in ein Dokument pro Teil auf. Markieren Sie, wo jedes Dokument beginnt, oder lassen Sie die KI die Schnitte vorschlagen. Die Originaldatei wird nicht aufbewahrt.',
  'uploadSplit.reading': 'PDF wird gelesen…',
  'uploadSplit.choose': 'PDF zum Aufteilen wählen',
  'uploadSplit.dropHint': 'oder hierher ziehen',
  'uploadSplit.defaultName': 'Gescanntes PDF',
  'uploadSplit.pages': {
    one: '{count} Seite. Klicken Sie auf eine Lücke zwischen Seiten, um dort zu schneiden.',
    other: '{count} Seiten. Klicken Sie auf eine Lücke zwischen Seiten, um dort zu schneiden.',
  },
  'uploadSplit.detect': 'Automatisch erkennen',
  'uploadSplit.enlarge': 'Seite {page} vergrößern',
  'uploadSplit.page': 'Seite {page}',
  'uploadSplit.splitAfter': 'Nach Seite {page} teilen',
  'uploadSplit.removeCut': 'Schnitt nach Seite {page} entfernen',
  'uploadSplit.enlarged': 'Seite {page}, vergrößert',
  'uploadSplit.previousPage': 'Vorherige Seite',
  'uploadSplit.nextPage': 'Nächste Seite',
  'uploadSplit.cutHere': 'Nach dieser Seite trennen',
  'uploadSplit.thumbSize': 'Vorschaugröße',
  'uploadSplit.sizeSmall': 'Klein',
  'uploadSplit.sizeMedium': 'Mittel',
  'uploadSplit.sizeLarge': 'Groß',
  'uploadSplit.summary': {
    one: '{count} Dokument: Seiten {ranges}',
    other: '{count} Dokumente: Seiten {ranges}',
  },
  'uploadSplit.splitInto': {
    one: 'In {count} Dokument aufteilen',
    other: 'In {count} Dokumente aufteilen',
  },
  'uploadSplit.analysing': 'Seite {done} von {total} wird analysiert…',
  'uploadSplit.analysingHint': 'Jede Seite wird gelesen, um zu finden, wo die Dokumente beginnen.',
  'uploadSplit.creating': '{done} von {total} wird erstellt…',
  'uploadSplit.creatingHint': 'Neue Dokumente werden für die OCR- und KI-Verarbeitung eingereiht.',
  'uploadSplit.created': {
    one: '{count} Dokument erstellt.',
    other: '{count} Dokumente erstellt.',
  },
  'uploadSplit.partsDuplicate': {
    one: '{count} Teil bereits in Ihrer Bibliothek.',
    other: '{count} Teile bereits in Ihrer Bibliothek.',
  },
  'uploadSplit.partsOversized': {
    one: '{count} Teil als zu groß übersprungen.',
    other: '{count} Teile als zu groß übersprungen.',
  },
  'uploadSplit.partsFailed': {
    one: '{count} Teil fehlgeschlagen.',
    other: '{count} Teile fehlgeschlagen.',
  },

  'ocrTest.unsupported':
    'Nicht unterstützter Dateityp. Verwenden Sie PDF, gängige Bildformate, DOCX oder PPTX.',
  'ocrTest.chooseFileError': 'Wählen Sie eine Datei zum Testen.',
  'ocrTest.chooseProvider': 'Wählen Sie einen OCR-Anbieter.',
  'ocrTest.meta': {
    one: '{chars} Zeichen · {provider} · {duration}',
    other: '{chars} Zeichen · {provider} · {duration}',
  },
  'ocrTest.failed': 'OCR-Test fehlgeschlagen',
  'ocrTest.title': 'OCR-Test',
  'ocrTest.intro':
    'Laden Sie eine Datei hoch und führen Sie die OCR mit einem konfigurierten Anbieter aus. Ergebnisse werden nicht gespeichert.',
  'ocrTest.provider': 'Anbieter',
  'ocrTest.loadingProviders': 'Anbieter werden geladen...',
  'ocrTest.noProviders': 'Keine Anbieter konfiguriert',
  'ocrTest.chooseFile': 'Datei wählen',
  'ocrTest.dropHint': 'oder hierher ziehen (max. 47 MB)',
  'ocrTest.running': 'OCR läuft...',
  'ocrTest.run': 'OCR ausführen',
  'ocrTest.result': 'Ergebnis',

  'maintenance.jobsPending': { one: '{count} Job wartend', other: '{count} Jobs wartend' },
  'maintenance.jobsRunning': { one: '{count} Job laufend', other: '{count} Jobs laufend' },
  'maintenance.pruned': '{correspondents} und {types} entfernt.',
  'maintenance.prunedCorrespondents': {
    one: '{count} Korrespondent',
    other: '{count} Korrespondenten',
  },
  'maintenance.prunedOptions': {
    one: 'Außerdem {count} Wert anderer Felder.',
    other: 'Außerdem {count} Werte anderer Felder.',
  },
  'maintenance.prunedTypes': { one: '{count} Dokumenttyp', other: '{count} Dokumenttypen' },
  'maintenance.reprocessConfirm': {
    one: '{count} fehlgeschlagenes Dokument erneut verarbeiten?',
    other: '{count} fehlgeschlagene Dokumente erneut verarbeiten?',
  },
  'maintenance.confirmSteps': 'Schritte: {steps}',
  'maintenance.confirmModels': 'Modelle: {models}',
  'maintenance.confirmOverwrite': 'Vorhandene Metadaten können überschrieben werden.',
  'maintenance.queued': {
    one: '{count} Dokument eingereiht.',
    other: '{count} Dokumente eingereiht.',
  },
  'maintenance.stillFailed': {
    one: '{count} Dokument weiterhin fehlgeschlagen – starten Sie einen weiteren Durchlauf, sobald die Warteschlange leer ist.',
    other:
      '{count} Dokumente weiterhin fehlgeschlagen – starten Sie einen weiteren Durchlauf, sobald die Warteschlange leer ist.',
  },
  'maintenance.noneLeft': 'Keine fehlgeschlagenen Dokumente mehr.',
  'maintenance.reprocessFailed': 'Erneute Verarbeitung fehlgeschlagen',
  'maintenance.embedConfirm': {
    one: '{count} Dokument einbetten?\n\nDer Text wird an den Embedding-Anbieter gesendet, der dafür abrechnet.',
    other:
      '{count} Dokumente einbetten?\n\nDer Text wird an den Embedding-Anbieter gesendet, der dafür abrechnet.',
  },
  'maintenance.embeddingStarted': {
    one: '{count} Dokument wird im Hintergrund eingebettet.',
    other: '{count} Dokumente werden im Hintergrund eingebettet.',
  },
  'maintenance.sweepRunning': 'Ein Durchlauf läuft bereits; diese Seite zeigt seinen Fortschritt.',
  'maintenance.embeddingFailed': 'Nachträgliches Einbetten fehlgeschlagen',
  'maintenance.scanFinished':
    'Scan abgeschlossen: {scanned} geprüft, {exact} exakte und {near} ähnliche markiert.',
  'maintenance.duplicateScanFailed': 'Duplikatsuche fehlgeschlagen',
  'maintenance.mailCounts':
    '{created} importiert, {skipped} bereits in der Bibliothek, {failed} fehlgeschlagen',
  'maintenance.mailStopped': 'Postfach-Scan abgebrochen: {error} ({counts}).',
  'maintenance.mailFinished': 'Postfach-Scan abgeschlossen: {counts}.',
  'maintenance.mailFailed': 'Postfach-Scan fehlgeschlagen',
  'maintenance.reindexed': {
    one: '{count} Dokument neu indiziert.',
    other: '{count} Dokumente neu indiziert.',
  },
  'maintenance.reindexFailed': 'Neuindizierung der Suche fehlgeschlagen',
  'maintenance.inFlight':
    'Verarbeitung läuft ({jobs}). Versuchen Sie es erneut, wenn die Warteschlange leer ist.',
  'maintenance.pruneFailed': 'Bereinigung veralteter Daten fehlgeschlagen',
  'maintenance.failedTitle': 'Fehlgeschlagene Verarbeitung',
  'maintenance.failedHint':
    'Reiht einen neuen Job für Dokumente ein, deren Verarbeitung fehlgeschlagen ist. Originale werden nie angetastet. Jobs laufen nacheinander, eine Charge leert sich also allmählich – verarbeiten Sie in Chargen statt alles auf einmal, um die Kosten für OCR und KI im Griff zu behalten.',
  'maintenance.steps': 'Schritte',
  'maintenance.batch': 'Charge',
  'maintenance.queueing': 'Wird eingereiht...',
  'maintenance.reprocessButton': '{count} fehlgeschlagene erneut verarbeiten',
  'maintenance.failedLoading': 'Anzahl fehlgeschlagener Dokumente wird geladen...',
  'maintenance.failedUnknown': 'Die Anzahl fehlgeschlagener Dokumente konnte nicht gelesen werden.',
  'maintenance.failedNone': 'Bei keinem Dokument ist die Verarbeitung fehlgeschlagen.',
  'maintenance.failedSome': {
    one: 'Bei {count} Dokument ist die Verarbeitung fehlgeschlagen.',
    other: 'Bei {count} Dokumenten ist die Verarbeitung fehlgeschlagen.',
  },
  'maintenance.queue': 'Warteschlange: {jobs}.',
  'maintenance.duplicatesTitle': 'Duplikate',
  'maintenance.duplicatesHint':
    'Ergänzt fehlende Prüfsummen und Fingerabdrücke und markiert dann exakte Duplikate (und Beinahe-Duplikate, wenn deren Erkennung in den Einstellungen aktiviert ist).',
  'maintenance.scanning': 'Wird gescannt...',
  'maintenance.scanDuplicates': 'Nach Duplikaten suchen',
  'maintenance.backfilled':
    '{checksums} Prüfsummen und {fingerprints} Fingerabdrücke ergänzt.',
  'maintenance.mailboxTitle': 'Postfach',
  'maintenance.mailboxHint':
    'Der Postfach-Scan importiert nur E-Mails, die nach der Einrichtung unter Einstellungen → Eingang eingegangen sind. Hier werden die Anhänge älterer E-Mails importiert, die zwischen zwei Tagen (einschließlich) eingegangen sind. Nachrichten werden nie verschoben oder gelöscht, und Anhänge, die bereits in der Bibliothek sind, werden übersprungen.',
  'maintenance.receivedFrom': 'Eingegangen ab',
  'maintenance.receivedTo': 'Eingegangen bis',
  'maintenance.scanMailbox': 'Postfach scannen',
  'maintenance.mailRunning':
    'E-Mails vom {from} bis {to} werden im Hintergrund gescannt. Das läuft weiter, auch wenn Sie diese Seite verlassen.',
  'maintenance.staleTitle': 'Veraltete Daten',
  'maintenance.staleHint':
    'Löscht Korrespondenten und Dokumenttypen, auf die kein Dokument mehr verweist – Reste von gelöschten Dokumenten, Umbenennungen oder einem abgebrochenen Import. Dokumente werden nie angetastet, Tags ebenso wenig: Diese legen Sie selbst an, ein unbenutzter ist also einfach einer, den Sie noch nicht vergeben haben. Gesperrt, solange Dokumente verarbeitet werden, damit nichts entfernt wird, was ein Job gleich zuordnen will.',
  'maintenance.clearing': 'Wird bereinigt...',
  'maintenance.clearStale': 'Veraltete Daten bereinigen',
  'maintenance.clearStaleConfirm':
    'Alle Korrespondenten und Dokumenttypen löschen, die kein Dokument verwendet? Dies kann nicht rückgängig gemacht werden.',
  'maintenance.waiting': 'Warten, bis die Warteschlange leer ist: {jobs}.',
  'account.limitsTitle': 'Instanzlimits',
  'account.limitsHint':
    'Von Ihrem Hosting-Anbieter gesetzt und beim Start gelesen; sie lassen sich daher nicht in den Einstellungen ändern. Ein Limit unter die bestehende Bibliothek zu senken löscht nie etwas – es verweigert nur die nächste Ergänzung.',
  'account.noLimits': 'Es gelten keine Limits.',
  'account.limitsMisconfigured':
    '{names} konnte nicht gelesen werden. Jeder Wert fiel auf unbegrenzt zurück und wird daher nicht durchgesetzt.',
  'account.limitsUpgrade':
    'Dokumente, die vor der Installation dieser Version hinzugefügt wurden, zählen mit null Seiten und null Bytes; diese beiden Werte können bei einer aktualisierten Bibliothek daher zu niedrig sein.',
  'maintenance.searchTitle': 'Suchindex',
  'maintenance.searchHint':
    'Die Volltextsuche ist ein abgeleiteter Bleve-Index. Bauen Sie ihn neu auf, wenn Suchergebnisse nach Importen oder einem Absturz veraltet wirken.',
  'maintenance.reindexing': 'Wird neu indiziert...',
  'maintenance.rebuild': 'Suchindex neu aufbauen',
  'maintenance.embeddingsTitle': 'Embeddings',
  'maintenance.embeddingsHint':
    'Deep Search sucht auch nach Bedeutung und braucht dafür einen Vektor für jede Passage. Uploads werden bei der Verarbeitung eingebettet; Dokumente, die älter als das Embedding-Modell sind, über einen Import kamen oder deren Text sich seitdem geändert hat, nicht. Dies arbeitet sie im Hintergrund ab, eine Charge nach der anderen.',
  'maintenance.embeddingLoading': 'Rückstand bei den Embeddings wird geladen...',
  'maintenance.embeddingUnknown': 'Der Rückstand bei den Embeddings konnte nicht gelesen werden.',
  'maintenance.noEmbeddingModel':
    'Es ist kein Embedding-Modell zugewiesen, daher kann nichts eingebettet werden. Wählen Sie eines unter {link}.',
  'maintenance.settingsLink': 'Einstellungen',
  'maintenance.embeddingProgress': 'Wird eingebettet... {embedded} von {total}',
  'maintenance.embedMissing': {
    one: '{count} fehlendes Dokument einbetten',
    other: '{count} fehlende Dokumente einbetten',
  },
  'maintenance.embeddingBackground':
    'Läuft im Hintergrund. Das Verlassen dieser Seite hält es nicht an.',
  'maintenance.embeddingScheduled':
    'Der Zeitplan bettet gerade im Hintergrund Dokumente ein.',
  'maintenance.embeddedWith': '{embedded} von {total} Dokumenten eingebettet mit {model}',
  'maintenance.statsPassages': { one: '{n} Passage', other: '{n} Passagen' },
  'maintenance.statsStale': '{n} veraltet',
  'maintenance.statsFailed': '{n} fehlgeschlagen',
  'unlock.title': 'Passwort eingeben',
  'unlock.description': 'Dieses PDF ist passwortgeschützt. Geben Sie sein Passwort einmal ein: Lemmary behält eine Kopie ohne Passwort und verarbeitet sie. Das Passwort selbst wird nicht gespeichert.',
  'unlock.password': 'Passwort',
  'unlock.submit': 'Entsperren',
  'unlock.submitting': 'Wird entsperrt…',
  'unlock.failed': 'Entsperren fehlgeschlagen.',
  'unlock.banner': 'Dieses PDF braucht sein Passwort, bevor es verarbeitet werden kann.',
}
