package i18n

var catalog = map[string]map[string]string{
	"%s is not installed; set it up with Manage on the Lemmary Engine provider first": {
		"de": "%s ist nicht installiert; richten Sie es zuerst über „Verwalten“ beim Anbieter Lemmary Engine ein",
		"ru": "%s не установлена; сначала настройте её через «Управлять» у провайдера Lemmary Engine",
	},
	"Lemmary Engine is already added. Choose Manage on it instead.": {
		"de": "Die Lemmary Engine ist bereits hinzugefügt. Wählen Sie stattdessen bei ihr „Verwalten“.",
		"ru": "Lemmary Engine уже добавлен. Вместо этого выберите у него «Управлять».",
	},
	"Unassign this provider from every job before switching it to Lemmary Engine.": {
		"de": "Lösen Sie diesen Anbieter von allen Aufgaben, bevor Sie ihn auf die Lemmary Engine umstellen.",
		"ru": "Прежде чем переключить этого провайдера на Lemmary Engine, отвяжите его от всех задач.",
	},
	"Lemmary Engine is not set up for this. Open Admin → AI → Providers and choose Manage on it.": {
		"de": "Die Lemmary Engine ist dafür nicht eingerichtet. Öffnen Sie Admin → KI → Anbieter und wählen Sie dort „Verwalten“.",
		"ru": "Lemmary Engine для этого не настроен. Откройте «Админ-панель → ИИ → Провайдеры» и выберите «Управлять».",
	},
	"Accept the model's licence before downloading it.": {
		"de": "Akzeptieren Sie die Lizenz des Modells, bevor Sie es herunterladen.",
		"ru": "Примите лицензию модели, прежде чем её скачивать.",
	},
	"Choose a Lemmary Engine provider.": {
		"de": "Wählen Sie einen Lemmary-Engine-Anbieter.",
		"ru": "Выберите провайдера Lemmary Engine.",
	},
	"Failed to read the accepted licences.": {
		"de": "Die akzeptierten Lizenzen konnten nicht gelesen werden.",
		"ru": "Не удалось прочитать принятые лицензии.",
	},
	"Failed to record the accepted licence.": {
		"de": "Die akzeptierte Lizenz konnte nicht gespeichert werden.",
		"ru": "Не удалось сохранить принятие лицензии.",
	},
	"Unknown licence.": {
		"de": "Unbekannte Lizenz.",
		"ru": "Неизвестная лицензия.",
	},
	"%s is not available on this CPU architecture yet.": {
		"de": "%s ist für diese CPU-Architektur noch nicht verfügbar.",
		"ru": "%s пока недоступна для этой архитектуры процессора.",
	},
	"Unknown Lemmary Engine model.": {
		"de": "Unbekanntes Lemmary-Engine-Modell.",
		"ru": "Неизвестная модель Lemmary Engine.",
	},
	"%s is limited to %d characters.": {
		"de": "%s ist auf %d Zeichen begrenzt.",
		"ru": "%s: не более %d символов.",
	},
	"%q is used by one of your rules; change or delete the rule first.": {
		"de": "%q wird von einer Ihrer Regeln verwendet; ändern oder löschen Sie zuerst die Regel.",
		"ru": "%q используется в одном из ваших правил; сначала измените или удалите правило.",
	},
	"%s must be a time such as 22:00": {
		"de": "%s muss eine Uhrzeit wie 22:00 sein",
		"ru": "%s должно быть временем, например 22:00",
	},
	"%s must be positive": {
		"de": "%s muss positiv sein",
		"ru": "%s должен быть положительным",
	},
	"A chat to resume is required.": {
		"de": "Ein fortzusetzender Chat ist erforderlich.",
		"ru": "Не указан чат для продолжения.",
	},
	"A detection is already in progress.": {
		"de": "Eine Erkennung läuft bereits.",
		"ru": "Определение уже выполняется.",
	},
	"A mailbox scan is already running. Try again shortly.": {
		"de": "Ein Postfach-Scan läuft bereits. Versuchen Sie es gleich noch einmal.",
		"ru": "Проверка почтового ящика уже выполняется. Повторите попытку чуть позже.",
	},
	"A message is required.": {
		"de": "Eine Nachricht ist erforderlich.",
		"ru": "Требуется сообщение.",
	},
	"A passkey response is required.": {
		"de": "Eine Passkey-Antwort ist erforderlich.",
		"ru": "Требуется ответ ключа доступа.",
	},
	"A password is required to initialise this instance.": {
		"de": "Zum Einrichten dieser Instanz ist ein Passwort erforderlich.",
		"ru": "Для настройки этого экземпляра требуется пароль.",
	},
	"A password is required.": {
		"de": "Ein Passwort ist erforderlich.",
		"ru": "Требуется пароль.",
	},
	"A reprocess job can only override the ocr, extract and embedding bindings.": {
		"de": "Ein Neuverarbeitungsauftrag kann nur die Zuordnungen ocr, extract und embedding überschreiben.",
		"ru": "Задание повторной обработки может переопределять только привязки ocr, extract и embedding.",
	},
	"A scan is already in progress.": {
		"de": "Ein Scan läuft bereits.",
		"ru": "Сканирование уже выполняется.",
	},
	"A split is already in progress.": {
		"de": "Eine Aufteilung läuft bereits.",
		"ru": "Разделение уже выполняется.",
	},
	"A rule has at most %d conditions and %d actions.": {
		"de": "Eine Regel hat höchstens %d Bedingungen und %d Aktionen.",
		"ru": "В правиле может быть не больше %d условий и %d действий.",
	},
	"A rule needs at least one action.": {
		"de": "Eine Regel braucht mindestens eine Aktion.",
		"ru": "В правиле должно быть хотя бы одно действие.",
	},
	"A tag assignment is already running.": {
		"de": "Eine Tag-Zuweisung läuft bereits.",
		"ru": "Назначение тегов уже выполняется.",
	},
	"A condition refers to a field, tag or value that does not exist.": {
		"de": "Eine Bedingung verweist auf ein Feld, einen Tag oder einen Wert, den es nicht gibt.",
		"ru": "Условие ссылается на поле, тег или значение, которых не существует.",
	},
	"A condition's comparison does not fit its field.": {
		"de": "Der Vergleich einer Bedingung passt nicht zu ihrem Feld.",
		"ru": "Сравнение в условии не подходит к его полю.",
	},
	"A condition's value does not fit its field.": {
		"de": "Der Wert einer Bedingung passt nicht zu ihrem Feld.",
		"ru": "Значение в условии не подходит к его полю.",
	},
	"A webhook needs an http or https URL.": {
		"de": "Ein Webhook braucht eine http- oder https-URL.",
		"ru": "Для вебхука нужен URL с http или https.",
	},
	"A webhook's secret is limited to %d characters.": {
		"de": "Das Geheimnis eines Webhooks ist auf %d Zeichen begrenzt.",
		"ru": "Секрет вебхука ограничен %d символами.",
	},
	"An AI action needs at least one field to fill.": {
		"de": "Eine KI-Aktion braucht mindestens ein Feld zum Ausfüllen.",
		"ru": "Для действия ИИ нужно хотя бы одно поле для заполнения.",
	},
	"An AI action's instructions are limited to %d characters.": {
		"de": "Die Anweisungen einer KI-Aktion sind auf %d Zeichen begrenzt.",
		"ru": "Инструкции для действия ИИ ограничены %d символами.",
	},
	"An action has an unknown type.": {
		"de": "Eine Aktion hat einen unbekannten Typ.",
		"ru": "У действия неизвестный тип.",
	},
	"An action refers to a field, tag or value that does not exist.": {
		"de": "Eine Aktion verweist auf ein Feld, einen Tag oder einen Wert, den es nicht gibt.",
		"ru": "Действие ссылается на поле, тег или значение, которых не существует.",
	},
	"An action's value does not fit its field.": {
		"de": "Der Wert einer Aktion passt nicht zu ihrem Feld.",
		"ru": "Значение в действии не подходит к его полю.",
	},
	"Incorrect password.": {
		"de": "Falsches Passwort.",
		"ru": "Неверный пароль.",
	},
	"Merging failed.": {
		"de": "Zusammenführen fehlgeschlagen.",
		"ru": "Не удалось объединить.",
	},
	"Option not found.": {
		"de": "Eintrag nicht gefunden.",
		"ru": "Запись не найдена.",
	},
	"Pick another entry of the same kind to merge into.": {
		"de": "Wählen Sie einen anderen Eintrag derselben Art als Ziel.",
		"ru": "Выберите другую запись того же вида, в которую нужно объединить.",
	},
	"The pattern %q is not a valid regular expression.": {
		"de": "Das Muster %q ist kein gültiger regulärer Ausdruck.",
		"ru": "Шаблон %q не является корректным регулярным выражением.",
	},
	"AI chat is not configured; update Settings.": {
		"de": "KI-Chat ist nicht konfiguriert; passen Sie die Einstellungen an.",
		"ru": "ИИ-чат не настроен; измените Настройки.",
	},
	"AI configuration is managed by your hosting provider and cannot be changed here.": {
		"de": "Die KI-Konfiguration wird von Ihrem Hosting-Anbieter verwaltet und kann hier nicht geändert werden.",
		"ru": "Конфигурацией ИИ управляет ваш хостинг-провайдер, здесь её изменить нельзя.",
	},
	"AI is not configured; update Settings.": {
		"de": "KI ist nicht konfiguriert; passen Sie die Einstellungen an.",
		"ru": "ИИ не настроен; измените Настройки.",
	},
	"AI search is not configured; update Settings.": {
		"de": "KI-Suche ist nicht konfiguriert; passen Sie die Einstellungen an.",
		"ru": "ИИ-поиск не настроен; измените Настройки.",
	},
	"API key is required.": {
		"de": "API-Schlüssel ist erforderlich.",
		"ru": "Требуется API-ключ.",
	},
	"Admin access required.": {
		"de": "Administratorzugriff erforderlich.",
		"ru": "Требуются права администратора.",
	},
	"Admin accounts cannot be changed here.": {
		"de": "Administratorkonten können hier nicht geändert werden.",
		"ru": "Учётные записи администраторов здесь изменить нельзя.",
	},
	"An admin account already exists.": {
		"de": "Ein Administratorkonto existiert bereits.",
		"ru": "Учётная запись администратора уже существует.",
	},
	"An import is already in progress.": {
		"de": "Ein Import läuft bereits.",
		"ru": "Импорт уже выполняется.",
	},
	"Assigning tags with AI needs a model; configure one in Settings.": {
		"de": "Für die Tag-Zuweisung per KI wird ein Modell benötigt; konfigurieren Sie eines in den Einstellungen.",
		"ru": "Для назначения тегов с помощью ИИ нужна модель; настройте её в Настройках.",
	},
	"Authentication required.": {
		"de": "Anmeldung erforderlich.",
		"ru": "Требуется вход в систему.",
	},
	"Automatic detection needs an extraction model; configure one in Settings.": {
		"de": "Die automatische Erkennung benötigt ein Extraktionsmodell; konfigurieren Sie eines in den Einstellungen.",
		"ru": "Для автоматического определения нужна модель извлечения; настройте её в Настройках.",
	},
	"Chat is unavailable.": {
		"de": "Chat ist nicht verfügbar.",
		"ru": "Чат недоступен.",
	},
	"Chat not found.": {
		"de": "Chat nicht gefunden.",
		"ru": "Чат не найден.",
	},
	"ChatGPT sign-in failed: %v": {
		"de": "ChatGPT-Anmeldung fehlgeschlagen: %v",
		"ru": "Не удалось войти через ChatGPT: %v",
	},
	"Chats are unavailable.": {
		"de": "Chats sind nicht verfügbar.",
		"ru": "Чаты недоступны.",
	},
	"Check the reply email address.": {
		"de": "Prüfen Sie die E-Mail-Adresse für die Antwort.",
		"ru": "Проверьте адрес электронной почты для ответа.",
	},
	"Choose the password that will unlock this archive. You will be given a recovery code — it is shown once.": {
		"de": "Wählen Sie das Passwort, mit dem dieses Archiv entsperrt wird. Sie erhalten einen Wiederherstellungscode – er wird nur einmal angezeigt.",
		"ru": "Выберите пароль, которым будет разблокироваться этот архив. Вы получите код восстановления — он показывается один раз.",
	},
	"Choose how many minutes of logs to attach.": {
		"de": "Wählen Sie, wie viele Minuten Logs angehängt werden.",
		"ru": "Выберите, за сколько минут приложить логи.",
	},
	"Choose what kind of feedback this is.": {
		"de": "Wählen Sie, welche Art von Feedback das ist.",
		"ru": "Выберите, к какому типу относится отзыв.",
	},
	"Continue": {
		"de": "Weiter",
		"ru": "Продолжить",
	},
	"Could not read the queue.": {
		"de": "Die Warteschlange konnte nicht gelesen werden.",
		"ru": "Не удалось прочитать очередь.",
	},
	"Could not read the unprocessed documents.": {
		"de": "Die unverarbeiteten Dokumente konnten nicht gelesen werden.",
		"ru": "Не удалось прочитать необработанные документы.",
	},
	"Could not save the translation.": {
		"de": "Die Übersetzung konnte nicht gespeichert werden.",
		"ru": "Не удалось сохранить перевод.",
	},
	"Could not start: %v": {
		"de": "Start fehlgeschlagen: %v",
		"ru": "Не удалось запустить: %v",
	},
	"Cross-origin requests are not accepted here.": {
		"de": "Ursprungsübergreifende Anfragen werden hier nicht angenommen.",
		"ru": "Запросы с другого источника здесь не принимаются.",
	},
	"Cross-site requests are not accepted here.": {
		"de": "Websiteübergreifende Anfragen werden hier nicht angenommen.",
		"ru": "Межсайтовые запросы здесь не принимаются.",
	},
	"Detection failed to start: %v": {
		"de": "Die Erkennung konnte nicht gestartet werden: %v",
		"ru": "Не удалось запустить определение: %v",
	},
	"Detection job not found.": {
		"de": "Erkennungsauftrag nicht gefunden.",
		"ru": "Задание определения не найдено.",
	},
	"Document has no OCR text yet.": {
		"de": "Das Dokument hat noch keinen OCR-Text.",
		"ru": "У документа ещё нет OCR-текста.",
	},
	"Document id is required.": {
		"de": "Dokument-ID ist erforderlich.",
		"ru": "Требуется ID документа.",
	},
	"Document not found.": {
		"de": "Dokument nicht gefunden.",
		"ru": "Документ не найден.",
	},
	"Duplicate scan failed.": {
		"de": "Duplikatsuche fehlgeschlagen.",
		"ru": "Не удалось выполнить поиск дубликатов.",
	},
	"Email cannot be empty.": {
		"de": "E-Mail darf nicht leer sein.",
		"ru": "Адрес электронной почты не может быть пустым.",
	},
	"Email is required.": {
		"de": "E-Mail ist erforderlich.",
		"ru": "Требуется адрес электронной почты.",
	},
	"Embedding backfill is unavailable.": {
		"de": "Das Nachberechnen von Embeddings ist nicht verfügbar.",
		"ru": "Создание недостающих эмбеддингов недоступно.",
	},
	"Expected a JSON body.": {
		"de": "JSON-Inhalt erwartet.",
		"ru": "Ожидалось тело запроса в формате JSON.",
	},
	"Expected a multipart upload.": {
		"de": "Multipart-Upload erwartet.",
		"ru": "Ожидалась загрузка в формате multipart.",
	},
	"Failed to cancel the run.": {
		"de": "Die Ausführung konnte nicht abgebrochen werden.",
		"ru": "Не удалось отменить выполнение.",
	},
	"Failed to check setup status.": {
		"de": "Der Einrichtungsstatus konnte nicht geprüft werden.",
		"ru": "Не удалось проверить состояние настройки.",
	},
	"Failed to complete passkey sign-in.": {
		"de": "Die Passkey-Anmeldung konnte nicht abgeschlossen werden.",
		"ru": "Не удалось завершить вход с ключом доступа.",
	},
	"Failed to count documents.": {
		"de": "Die Dokumente konnten nicht gezählt werden.",
		"ru": "Не удалось подсчитать документы.",
	},
	"Failed to create admin account.": {
		"de": "Das Administratorkonto konnte nicht erstellt werden.",
		"ru": "Не удалось создать учётную запись администратора.",
	},
	"Failed to create provider: %v": {
		"de": "Der Anbieter konnte nicht erstellt werden: %v",
		"ru": "Не удалось создать провайдера: %v",
	},
	"Failed to create the token.": {
		"de": "Das Token konnte nicht erstellt werden.",
		"ru": "Не удалось создать токен.",
	},
	"Failed to create user.": {
		"de": "Der Benutzer konnte nicht erstellt werden.",
		"ru": "Не удалось создать пользователя.",
	},
	"Failed to delete provider.": {
		"de": "Der Anbieter konnte nicht gelöscht werden.",
		"ru": "Не удалось удалить провайдера.",
	},
	"Failed to delete the chat.": {
		"de": "Der Chat konnte nicht gelöscht werden.",
		"ru": "Не удалось удалить чат.",
	},
	"Failed to delete user.": {
		"de": "Der Benutzer konnte nicht gelöscht werden.",
		"ru": "Не удалось удалить пользователя.",
	},
	"Failed to ensure user account: %v": {
		"de": "Das Benutzerkonto konnte nicht bereitgestellt werden: %v",
		"ru": "Не удалось подготовить учётную запись пользователя: %v",
	},
	"Failed to fork the chat.": {
		"de": "Der Chat konnte nicht abgezweigt werden.",
		"ru": "Не удалось создать ответвление чата.",
	},
	"Failed to list documents.": {
		"de": "Die Dokumente konnten nicht aufgelistet werden.",
		"ru": "Не удалось получить список документов.",
	},
	"Failed to list passkeys.": {
		"de": "Die Passkeys konnten nicht aufgelistet werden.",
		"ru": "Не удалось получить список ключей доступа.",
	},
	"Failed to list providers.": {
		"de": "Die Anbieter konnten nicht aufgelistet werden.",
		"ru": "Не удалось получить список провайдеров.",
	},
	"Failed to list tags.": {
		"de": "Die Tags konnten nicht aufgelistet werden.",
		"ru": "Не удалось получить список тегов.",
	},
	"Failed to list tokens.": {
		"de": "Die Tokens konnten nicht aufgelistet werden.",
		"ru": "Не удалось получить список токенов.",
	},
	"Failed to list users.": {
		"de": "Die Benutzer konnten nicht aufgelistet werden.",
		"ru": "Не удалось получить список пользователей.",
	},
	"Failed to load embedding statistics.": {
		"de": "Die Embedding-Statistik konnte nicht geladen werden.",
		"ru": "Не удалось загрузить статистику эмбеддингов.",
	},
	"Failed to load existing passkeys.": {
		"de": "Die vorhandenen Passkeys konnten nicht geladen werden.",
		"ru": "Не удалось загрузить существующие ключи доступа.",
	},
	"Failed to load models from the provider.": {
		"de": "Die Modelle konnten nicht vom Anbieter geladen werden.",
		"ru": "Не удалось загрузить модели от провайдера.",
	},
	"Failed to load the account.": {
		"de": "Das Konto konnte nicht geladen werden.",
		"ru": "Не удалось загрузить учётную запись.",
	},
	"Failed to load the passkey.": {
		"de": "Der Passkey konnte nicht geladen werden.",
		"ru": "Не удалось загрузить ключ доступа.",
	},
	"Failed to load the timeline.": {
		"de": "Die Zeitleiste konnte nicht geladen werden.",
		"ru": "Не удалось загрузить хронологию.",
	},
	"Failed to load user.": {
		"de": "Der Benutzer konnte nicht geladen werden.",
		"ru": "Не удалось загрузить пользователя.",
	},
	"Failed to open storage.": {
		"de": "Der Dateispeicher konnte nicht geöffnet werden.",
		"ru": "Не удалось открыть файловое хранилище.",
	},
	"Failed to prepare the document tools.": {
		"de": "Die Dokumentwerkzeuge konnten nicht vorbereitet werden.",
		"ru": "Не удалось подготовить инструменты для документов.",
	},
	"Failed to prepare the passkey request.": {
		"de": "Die Passkey-Anfrage konnte nicht vorbereitet werden.",
		"ru": "Не удалось подготовить запрос ключа доступа.",
	},
	"Failed to prepare upload.": {
		"de": "Der Upload konnte nicht vorbereitet werden.",
		"ru": "Не удалось подготовить загрузку.",
	},
	"Failed to read instance usage.": {
		"de": "Die Nutzung der Instanz konnte nicht gelesen werden.",
		"ru": "Не удалось получить данные об использовании экземпляра.",
	},
	"Failed to read the PDF.": {
		"de": "Das PDF konnte nicht gelesen werden.",
		"ru": "Не удалось прочитать PDF.",
	},
	"Failed to read the archive.": {
		"de": "Das Archiv konnte nicht gelesen werden.",
		"ru": "Не удалось прочитать архив.",
	},
	"Failed to remove the passkey.": {
		"de": "Der Passkey konnte nicht entfernt werden.",
		"ru": "Не удалось удалить ключ доступа.",
	},
	"Failed to rename the chat.": {
		"de": "Der Chat konnte nicht umbenannt werden.",
		"ru": "Не удалось переименовать чат.",
	},
	"Failed to rename the passkey.": {
		"de": "Der Passkey konnte nicht umbenannt werden.",
		"ru": "Не удалось переименовать ключ доступа.",
	},
	"Failed to resolve document owner.": {
		"de": "Der Eigentümer des Dokuments konnte nicht ermittelt werden.",
		"ru": "Не удалось определить владельца документа.",
	},
	"Failed to revoke the token.": {
		"de": "Das Token konnte nicht widerrufen werden.",
		"ru": "Не удалось отозвать токен.",
	},
	"Feedback could not be sent. Try again later.": {
		"de": "Das Feedback konnte nicht gesendet werden. Versuchen Sie es später noch einmal.",
		"ru": "Не удалось отправить отзыв. Повторите попытку позже.",
	},
	"Keep the message under %d characters.": {
		"de": "Die Nachricht darf höchstens %d Zeichen lang sein.",
		"ru": "Сообщение должно быть не длиннее %d символов.",
	},
	"This PDF is password-protected. Upload it on the Files tab and unlock it there.": {
		"de": "Dieses PDF ist passwortgeschützt. Laden Sie es über den Tab „Dateien“ hoch und entsperren Sie es dort.",
		"ru": "Этот PDF защищён паролем. Загрузите его на вкладке «Файлы» и разблокируйте там.",
	},
	"This document is not waiting for a password.": {
		"de": "Dieses Dokument wartet nicht auf ein Passwort.",
		"ru": "Этот документ не ожидает пароля.",
	},
	"Too much feedback from this install. Try again in an hour.": {
		"de": "Zu viel Feedback von dieser Installation. Versuchen Sie es in einer Stunde noch einmal.",
		"ru": "Слишком много отзывов с этой установки. Повторите попытку через час.",
	},
	"Unlocking failed.": {
		"de": "Entsperren fehlgeschlagen.",
		"ru": "Не удалось разблокировать.",
	},
	"unknown custom field %q": {
		"de": "Unbekanntes eigenes Feld %q",
		"ru": "Неизвестное пользовательское поле %q",
	},
	"%s must be a name": {
		"de": "%s muss ein Name sein",
		"ru": "%s: нужно указать название",
	},
	"%s must be a %s": {
		"de": "%s muss vom Typ %s sein",
		"ru": "%s: ожидается значение типа %s",
	},
	"%s must be one of: %s": {
		"de": "%s muss eines davon sein: %s",
		"ru": "%s: допустимые значения — %s",
	},
	"only a choice field has choices": {
		"de": "Nur ein Auswahlfeld hat Auswahlwerte",
		"ru": "Значения бывают только у поля с выбором из списка",
	},
	"%s needs at least one choice": {
		"de": "%s braucht mindestens einen Auswahlwert",
		"ru": "%s: нужно хотя бы одно значение",
	},
	"a choice needs a name": {
		"de": "Ein Auswahlwert braucht einen Namen",
		"ru": "У значения должно быть название",
	},
	"unknown choice %q": {
		"de": "Unbekannter Auswahlwert %q",
		"ru": "Неизвестное значение %q",
	},
	"the choice %q is listed twice": {
		"de": "Der Auswahlwert %q steht doppelt in der Liste",
		"ru": "Значение %q указано дважды",
	},
	"Failed to save settings.": {
		"de": "Die Einstellungen konnten nicht gespeichert werden.",
		"ru": "Не удалось сохранить настройки.",
	},
	"Failed to save the application name or accent color.": {
		"de": "Der Anwendungsname oder die Akzentfarbe konnte nicht gespeichert werden.",
		"ru": "Не удалось сохранить название приложения или акцентный цвет.",
	},
	"Failed to save the passkey.": {
		"de": "Der Passkey konnte nicht gespeichert werden.",
		"ru": "Не удалось сохранить ключ доступа.",
	},
	"Failed to save the scan.": {
		"de": "Der Scan konnte nicht gespeichert werden.",
		"ru": "Не удалось сохранить скан.",
	},
	"Failed to save upload.": {
		"de": "Der Upload konnte nicht gespeichert werden.",
		"ru": "Не удалось сохранить загрузку.",
	},
	"Failed to save user.": {
		"de": "Der Benutzer konnte nicht gespeichert werden.",
		"ru": "Не удалось сохранить пользователя.",
	},
	"Failed to sign out.": {
		"de": "Die Abmeldung ist fehlgeschlagen.",
		"ru": "Не удалось выйти.",
	},
	"Failed to start passkey registration.": {
		"de": "Die Passkey-Registrierung konnte nicht gestartet werden.",
		"ru": "Не удалось начать регистрацию ключа доступа.",
	},
	"Failed to start passkey sign-in.": {
		"de": "Die Passkey-Anmeldung konnte nicht gestartet werden.",
		"ru": "Не удалось начать вход с ключом доступа.",
	},
	"Failed to store the ChatGPT sign-in.": {
		"de": "Die ChatGPT-Anmeldung konnte nicht gespeichert werden.",
		"ru": "Не удалось сохранить вход через ChatGPT.",
	},
	"Failed to update provider: %v": {
		"de": "Der Anbieter konnte nicht aktualisiert werden: %v",
		"ru": "Не удалось обновить провайдера: %v",
	},
	"Failed to verify provider usage.": {
		"de": "Die Verwendung des Anbieters konnte nicht geprüft werden.",
		"ru": "Не удалось проверить использование провайдера.",
	},
	"File exceeds %d byte limit.": {
		"de": "Die Datei überschreitet das Limit von %d Byte.",
		"ru": "Файл превышает лимит в %d байт.",
	},
	"File is required.": {
		"de": "Datei ist erforderlich.",
		"ru": "Требуется файл.",
	},
	"Import failed to start: %v": {
		"de": "Der Import konnte nicht gestartet werden: %v",
		"ru": "Не удалось запустить импорт: %v",
	},
	"Import job not found.": {
		"de": "Importauftrag nicht gefunden.",
		"ru": "Задание импорта не найдено.",
	},
	"Initialisation failed.": {
		"de": "Einrichtung fehlgeschlagen.",
		"ru": "Не удалось выполнить настройку.",
	},
	"Invalid JSON body.": {
		"de": "Ungültiger JSON-Inhalt.",
		"ru": "Некорректное тело JSON.",
	},
	"Invalid email address.": {
		"de": "Ungültige E-Mail-Adresse.",
		"ru": "Некорректный адрес электронной почты.",
	},
	"Invalid multipart form.": {
		"de": "Ungültiges Multipart-Formular.",
		"ru": "Некорректная форма multipart.",
	},
	"Invalid request body.": {
		"de": "Ungültiger Anfrageinhalt.",
		"ru": "Некорректное тело запроса.",
	},
	"Its contents are encrypted on disk. Sign in to decrypt them for this session.": {
		"de": "Sein Inhalt ist auf dem Datenträger verschlüsselt. Melden Sie sich an, um ihn für diese Sitzung zu entschlüsseln.",
		"ru": "Его содержимое зашифровано на диске. Войдите, чтобы расшифровать его на этот сеанс.",
	},
	"Locked": {
		"de": "Gesperrt",
		"ru": "Заблокировано",
	},
	"No PDF files found in the archive.": {
		"de": "Im Archiv wurden keine PDF-Dateien gefunden.",
		"ru": "В архиве не найдено PDF-файлов.",
	},
	"No documents found in the archive.": {
		"de": "Im Archiv wurden keine Dokumente gefunden.",
		"ru": "В архиве не найдено документов.",
	},
	"No documents match the research filters.": {
		"de": "Keine Dokumente entsprechen den Recherchefiltern.",
		"ru": "Ни один документ не подходит под фильтры исследования.",
	},
	"No embedding model is bound. Choose one in Settings before embedding the archive.": {
		"de": "Es ist kein Embedding-Modell zugeordnet. Wählen Sie eines in den Einstellungen, bevor Sie Embeddings für das Archiv erzeugen.",
		"ru": "Модель эмбеддингов не привязана. Выберите её в Настройках, прежде чем создавать эмбеддинги для архива.",
	},
	"No importable files found in the archive.": {
		"de": "Im Archiv wurden keine importierbaren Dateien gefunden.",
		"ru": "В архиве не найдено файлов для импорта.",
	},
	"No result language is set; update Settings.": {
		"de": "Es ist keine Ergebnissprache festgelegt; passen Sie die Einstellungen an.",
		"ru": "Язык результата не задан; измените Настройки.",
	},
	"Not available on an instance run by a hosting provider.": {
		"de": "Auf einer von einem Hosting-Anbieter betriebenen Instanz nicht verfügbar.",
		"ru": "Недоступно на экземпляре, которым управляет хостинг-провайдер.",
	},
	"Not found.": {
		"de": "Nicht gefunden.",
		"ru": "Не найдено.",
	},
	"OCR extraction failed; check the server logs for details.": {
		"de": "Die OCR-Erkennung ist fehlgeschlagen; Details finden Sie in den Server-Logs.",
		"ru": "Не удалось выполнить OCR; подробности в журналах сервера.",
	},
	"OCR requires %s provider": {
		"de": "OCR benötigt einen passenden Anbieter (%s)",
		"ru": "для OCR нужен подходящий провайдер (%s)",
	},
	"POST required.": {
		"de": "POST erforderlich.",
		"ru": "Требуется метод POST.",
	},
	"Page not found.": {
		"de": "Seite nicht gefunden.",
		"ru": "Страница не найдена.",
	},
	"Passkey not found.": {
		"de": "Passkey nicht gefunden.",
		"ru": "Ключ доступа не найден.",
	},
	"Passkeys need a hostname, not an IP address, and the page must be served over HTTPS (or from localhost). Reach this app by its domain name, or set PASSKEY_RP_ID and PASSKEY_ORIGINS.": {
		"de": "Passkeys benötigen einen Hostnamen statt einer IP-Adresse, und die Seite muss über HTTPS (oder von localhost) ausgeliefert werden. Rufen Sie diese App über ihren Domainnamen auf oder setzen Sie PASSKEY_RP_ID und PASSKEY_ORIGINS.",
		"ru": "Для ключей доступа нужно имя хоста, а не IP-адрес, и страница должна открываться по HTTPS (или с localhost). Откройте приложение по доменному имени или задайте PASSKEY_RP_ID и PASSKEY_ORIGINS.",
	},
	"Passkeys need a secure connection. Serve this app over HTTPS, or open it from localhost.": {
		"de": "Passkeys benötigen eine sichere Verbindung. Stellen Sie diese App über HTTPS bereit oder öffnen Sie sie über localhost.",
		"ru": "Для ключей доступа нужно защищённое соединение. Откройте приложение по HTTPS или с localhost.",
	},
	"Passkeys need the hostname localhost rather than a loopback IP address. Open this app at localhost (for example http://localhost:8090) and try again.": {
		"de": "Passkeys benötigen den Hostnamen localhost statt einer Loopback-IP-Adresse. Öffnen Sie diese App über localhost (zum Beispiel http://localhost:8090) und versuchen Sie es erneut.",
		"ru": "Для ключей доступа нужно имя хоста localhost, а не loopback-IP-адрес. Откройте приложение по адресу localhost (например, http://localhost:8090) и повторите попытку.",
	},
	"Password": {
		"de": "Passwort",
		"ru": "Пароль",
	},
	"Password cannot be empty.": {
		"de": "Das Passwort darf nicht leer sein.",
		"ru": "Пароль не может быть пустым.",
	},
	"Password is required.": {
		"de": "Passwort ist erforderlich.",
		"ru": "Требуется пароль.",
	},
	"Password must be at least 8 characters.": {
		"de": "Das Passwort muss mindestens 8 Zeichen lang sein.",
		"ru": "Пароль должен содержать не менее 8 символов.",
	},
	"Passwords do not match.": {
		"de": "Die Passwörter stimmen nicht überein.",
		"ru": "Пароли не совпадают.",
	},
	"Processing hours must start and end at different times.": {
		"de": "Die Verarbeitungszeiten müssen zu unterschiedlichen Uhrzeiten beginnen und enden.",
		"ru": "Часы обработки должны начинаться и заканчиваться в разное время.",
	},
	"Processing hours need a start and an end time.": {
		"de": "Für die Verarbeitungszeiten sind eine Start- und eine Endzeit erforderlich.",
		"ru": "Для часов обработки нужно указать время начала и окончания.",
	},
	"Provider is assigned to OCR, extraction, chat, search, embeddings, or web search. Unassign it first.": {
		"de": "Der Anbieter ist OCR, Extraktion, Chat, Suche, Embeddings oder Websuche zugeordnet. Heben Sie die Zuordnung zuerst auf.",
		"ru": "Провайдер назначен для OCR, извлечения, чата, поиска, эмбеддингов или веб-поиска. Сначала снимите назначение.",
	},
	"Provider is bound to OCR and must stay an SDK that can read a document (%s).": {
		"de": "Der Anbieter ist OCR zugeordnet und muss ein SDK bleiben, das Dokumente lesen kann (%s).",
		"ru": "Провайдер привязан к OCR и должен оставаться SDK, умеющим читать документы (%s).",
	},
	"Provider is bound to embeddings and must stay an SDK that can embed (%s).": {
		"de": "Der Anbieter ist Embeddings zugeordnet und muss ein SDK bleiben, das Embeddings erzeugen kann (%s).",
		"ru": "Провайдер привязан к эмбеддингам и должен оставаться SDK, умеющим создавать эмбеддинги (%s).",
	},
	"Provider is bound to extraction or research and must stay an LLM SDK (%s).": {
		"de": "Der Anbieter ist Extraktion oder Recherche zugeordnet und muss ein LLM-SDK bleiben (%s).",
		"ru": "Провайдер привязан к извлечению или исследованию и должен оставаться LLM SDK (%s).",
	},
	"Provider is bound to web search and must stay an SDK that can search the web (%s).": {
		"de": "Der Anbieter ist der Websuche zugeordnet und muss ein SDK bleiben, das im Web suchen kann (%s).",
		"ru": "Провайдер привязан к веб-поиску и должен оставаться SDK, умеющим искать в интернете (%s).",
	},
	"Provider is required.": {
		"de": "Anbieter ist erforderlich.",
		"ru": "Требуется провайдер.",
	},
	"Provider not found.": {
		"de": "Anbieter nicht gefunden.",
		"ru": "Провайдер не найден.",
	},
	"Providers are unavailable.": {
		"de": "Anbieter sind nicht verfügbar.",
		"ru": "Провайдеры недоступны.",
	},
	"Recovery code": {
		"de": "Wiederherstellungscode",
		"ru": "Код восстановления",
	},
	"Reindex failed.": {
		"de": "Neuindizierung fehlgeschlagen.",
		"ru": "Не удалось переиндексировать.",
	},
	"Report not found.": {
		"de": "Bericht nicht gefunden.",
		"ru": "Отчёт не найден.",
	},
	"Reprocess failed.": {
		"de": "Neuverarbeitung fehlgeschlagen.",
		"ru": "Не удалось выполнить повторную обработку.",
	},
	"Scan job not found.": {
		"de": "Scanauftrag nicht gefunden.",
		"ru": "Задание сканирования не найдено.",
	},
	"Scan not found or expired.": {
		"de": "Scan nicht gefunden oder abgelaufen.",
		"ru": "Скан не найден или устарел.",
	},
	"Search failed.": {
		"de": "Suche fehlgeschlagen.",
		"ru": "Не удалось выполнить поиск.",
	},
	"Search index is not ready.": {
		"de": "Der Suchindex ist noch nicht bereit.",
		"ru": "Поисковый индекс ещё не готов.",
	},
	"Search is unavailable.": {
		"de": "Suche ist nicht verfügbar.",
		"ru": "Поиск недоступен.",
	},
	"Send this request as application/json.": {
		"de": "Senden Sie diese Anfrage als application/json.",
		"ru": "Отправьте этот запрос как application/json.",
	},
	"Set up encryption": {
		"de": "Verschlüsselung einrichten",
		"ru": "Настройка шифрования",
	},
	"Split job not found.": {
		"de": "Aufteilungsauftrag nicht gefunden.",
		"ru": "Задание разделения не найдено.",
	},
	"Stale data cleanup failed.": {
		"de": "Bereinigung veralteter Daten fehlgeschlagen.",
		"ru": "Не удалось очистить устаревшие данные.",
	},
	"Superuser access required.": {
		"de": "Superuser-Zugriff erforderlich.",
		"ru": "Требуются права суперпользователя.",
	},
	"Tag assignment job not found.": {
		"de": "Tag-Zuweisungsauftrag nicht gefunden.",
		"ru": "Задание назначения тегов не найдено.",
	},
	"Tag not found.": {
		"de": "Tag nicht gefunden.",
		"ru": "Тег не найден.",
	},
	"That answer is no longer in this chat.": {
		"de": "Diese Antwort ist nicht mehr in diesem Chat.",
		"ru": "Этого ответа больше нет в этом чате.",
	},
	"That credential did not unlock this instance.": {
		"de": "Diese Zugangsdaten haben die Instanz nicht entsperrt.",
		"ru": "Эти учётные данные не разблокировали экземпляр.",
	},
	"That passkey was not accepted.": {
		"de": "Dieser Passkey wurde nicht akzeptiert.",
		"ru": "Этот ключ доступа не принят.",
	},
	"That scan expired. Start a new one.": {
		"de": "Dieser Scan ist abgelaufen. Starten Sie einen neuen.",
		"ru": "Срок действия скана истёк. Начните новый.",
	},
	"The OCR text changed while it was being translated; try again.": {
		"de": "Der OCR-Text hat sich während der Übersetzung geändert; versuchen Sie es erneut.",
		"ru": "OCR-текст изменился во время перевода; повторите попытку.",
	},
	"The PDF has too many pages to split at once.": {
		"de": "Das PDF hat zu viele Seiten, um es auf einmal aufzuteilen.",
		"ru": "В PDF слишком много страниц, чтобы разделить его за один раз.",
	},
	"The PDF is too large.": {
		"de": "Das PDF ist zu groß.",
		"ru": "PDF слишком большой.",
	},
	"The archive decompresses beyond the allowed size.": {
		"de": "Das Archiv überschreitet entpackt die zulässige Größe.",
		"ru": "После распаковки архив превышает допустимый размер.",
	},
	"The archive holds too many PDF files to import at once.": {
		"de": "Das Archiv enthält zu viele PDF-Dateien, um sie auf einmal zu importieren.",
		"ru": "В архиве слишком много PDF-файлов для импорта за один раз.",
	},
	"The archive holds too many documents to import at once.": {
		"de": "Das Archiv enthält zu viele Dokumente, um sie auf einmal zu importieren.",
		"ru": "В архиве слишком много документов для импорта за один раз.",
	},
	"The archive holds too many importable files to import at once.": {
		"de": "Das Archiv enthält zu viele importierbare Dateien, um sie auf einmal zu importieren.",
		"ru": "В архиве слишком много файлов для импорта за один раз.",
	},
	"The archive is too large.": {
		"de": "Das Archiv ist zu groß.",
		"ru": "Архив слишком большой.",
	},
	"The archive was created by a newer version of Lemmary.": {
		"de": "Das Archiv wurde mit einer neueren Version von Lemmary erstellt.",
		"ru": "Архив создан более новой версией Lemmary.",
	},
	"The address %s is link-local, multicast or a cloud metadata endpoint, which is never allowed.": {
		"de": "Die Adresse %s ist eine Link-Local-, Multicast- oder Cloud-Metadaten-Adresse und ist nie erlaubt.",
		"ru": "Адрес %s — link-local, multicast или адрес облачных метаданных; такие адреса запрещены всегда.",
	},
	"The address %s is on a private network, and this server refuses those (IMPORT_ALLOW_PRIVATE=0).": {
		"de": "Die Adresse %s liegt in einem privaten Netz, und dieser Server lehnt solche ab (IMPORT_ALLOW_PRIVATE=0).",
		"ru": "Адрес %s находится в частной сети, а этот сервер такие адреса отклоняет (IMPORT_ALLOW_PRIVATE=0).",
	},
	"The model stopped before the end of the document; it is too long to translate in one reply of this model.": {
		"de": "Das Modell hat vor dem Ende des Dokuments aufgehört; es ist zu lang, um es in einer Antwort dieses Modells zu übersetzen.",
		"ru": "Модель остановилась, не дойдя до конца документа; он слишком длинный, чтобы перевести его в одном ответе этой модели.",
	},
	"The passkey response could not be read.": {
		"de": "Die Passkey-Antwort konnte nicht gelesen werden.",
		"ru": "Не удалось прочитать ответ ключа доступа.",
	},
	"The report could not be created.": {
		"de": "Der Bericht konnte nicht erstellt werden.",
		"ru": "Не удалось создать отчёт.",
	},
	"The research filters match more than %d documents. Narrow them.": {
		"de": "Die Recherchefilter treffen auf mehr als %d Dokumente zu. Schränken Sie sie ein.",
		"ru": "Под фильтры исследования подходит больше %d документов. Сузьте их.",
	},
	"The upload is not a readable Lemmary export archive.": {
		"de": "Der Upload ist kein lesbares Lemmary-Exportarchiv.",
		"ru": "Загруженный файл не является читаемым архивом экспорта Lemmary.",
	},
	"The upload is not a readable PDF.": {
		"de": "Der Upload ist kein lesbares PDF.",
		"ru": "Загруженный файл не является читаемым PDF.",
	},
	"The upload is not a readable zip archive.": {
		"de": "Der Upload ist kein lesbares ZIP-Archiv.",
		"ru": "Загруженный файл не является читаемым ZIP-архивом.",
	},
	"This PDF has only one page, so there is nothing to split. Use the Files tab to upload it.": {
		"de": "Dieses PDF hat nur eine Seite, es gibt also nichts aufzuteilen. Laden Sie es über den Tab „Dateien“ hoch.",
		"ru": "В этом PDF только одна страница, делить нечего. Загрузите его на вкладке «Файлы».",
	},
	"This answer could not be saved, so the chat will not appear in your history.": {
		"de": "Diese Antwort konnte nicht gespeichert werden, daher erscheint der Chat nicht in Ihrem Verlauf.",
		"ru": "Этот ответ не удалось сохранить, поэтому чат не появится в вашей истории.",
	},
	"This answer could not be saved. The research behind it was, so asking again will not repeat it.": {
		"de": "Diese Antwort konnte nicht gespeichert werden. Die Recherche dahinter schon, eine erneute Frage wiederholt sie also nicht.",
		"ru": "Этот ответ не удалось сохранить. Исследование, на котором он основан, сохранено, поэтому повторный вопрос не запустит его заново.",
	},
	"This archive is locked": {
		"de": "Dieses Archiv ist gesperrt",
		"ru": "Этот архив заблокирован",
	},
	"This chat is a %s chat and cannot change mode. Start a new chat to switch.": {
		"de": "Dieser Chat läuft im Modus „%s“ und kann den Modus nicht wechseln. Starten Sie zum Wechseln einen neuen Chat.",
		"ru": "Этот чат работает в режиме «%s», и сменить режим нельзя. Чтобы переключиться, начните новый чат.",
	},
	"This chat is already working on a question. Wait for it to finish, or stop it first.": {
		"de": "Dieser Chat bearbeitet bereits eine Frage. Warten Sie, bis sie fertig ist, oder stoppen Sie sie zuerst.",
		"ru": "Этот чат уже обрабатывает вопрос. Дождитесь завершения или сначала остановите его.",
	},
	"This document is already in your library.": {
		"de": "Dieses Dokument ist bereits in Ihrer Bibliothek.",
		"ru": "Этот документ уже есть в вашей библиотеке.",
	},
	"This file has %d pages, over the %d-page limit for a single document.": {
		"de": "Diese Datei hat %d Seiten und überschreitet die Grenze von %d Seiten für ein einzelnes Dokument.",
		"ru": "Страниц в этом файле: %d, это больше предела для одного документа (страниц: %d).",
	},
	"This file has %d pages. Text can be extracted from at most %d.": {
		"de": "Diese Datei hat %d Seiten. Text kann aus höchstens %d extrahiert werden.",
		"ru": "Страниц в этом файле: %d. Текст можно извлечь не более чем из %d.",
	},
	"This file is %s, over the %s limit for a single document.": {
		"de": "Diese Datei ist %s groß und überschreitet die Grenze von %s für ein einzelnes Dokument.",
		"ru": "Размер этого файла — %s, это больше предела в %s для одного документа.",
	},
	"This instance allows %d accounts beyond the admin account and already has that many.": {
		"de": "Diese Instanz erlaubt %d Konten zusätzlich zum Administratorkonto und hat bereits so viele.",
		"ru": "Этот экземпляр допускает дополнительных учётных записей (помимо администратора): %d, и все они уже созданы.",
	},
	"This instance does not allow accounts beyond the admin account.": {
		"de": "Diese Instanz erlaubt keine Konten zusätzlich zum Administratorkonto.",
		"ru": "Этот экземпляр не допускает учётных записей помимо администратора.",
	},
	"This instance holds %d of %d documents, so there is no room for %d more.": {
		"de": "Diese Instanz enthält %d von %d Dokumenten, daher ist kein Platz für %d weitere.",
		"ru": "В этом экземпляре документов: %d из %d, места для ещё %d нет.",
	},
	"This instance holds %d of %d documents, so there is no room for another.": {
		"de": "Diese Instanz enthält %d von %d Dokumenten, daher ist kein Platz für ein weiteres.",
		"ru": "В этом экземпляре документов: %d из %d, места для ещё одного нет.",
	},
	"This instance holds %d of %d pages, and this would add %d.": {
		"de": "Diese Instanz enthält %d von %d Seiten, und dies würde %d hinzufügen.",
		"ru": "В этом экземпляре занято страниц: %d из %d, а это добавит ещё %d.",
	},
	"This instance uses %s of its %s of storage, and this would add %s.": {
		"de": "Diese Instanz belegt %s von %s Speicher, und dies würde %s hinzufügen.",
		"ru": "Этот экземпляр использует %s из %s хранилища, а это добавит ещё %s.",
	},
	"This passkey could not be verified.": {
		"de": "Dieser Passkey konnte nicht verifiziert werden.",
		"ru": "Не удалось проверить этот ключ доступа.",
	},
	"This passkey is the only way to sign in to this account. Enable password sign-in or add another passkey first.": {
		"de": "Dieser Passkey ist die einzige Anmeldemöglichkeit für dieses Konto. Aktivieren Sie zuerst die Passwort-Anmeldung oder fügen Sie einen weiteren Passkey hinzu.",
		"ru": "Этот ключ доступа — единственный способ входа в эту учётную запись. Сначала включите вход по паролю или добавьте ещё один ключ доступа.",
	},
	"This passkey request expired. Start again.": {
		"de": "Diese Passkey-Anfrage ist abgelaufen. Beginnen Sie erneut.",
		"ru": "Срок действия запроса ключа доступа истёк. Начните заново.",
	},
	"This provider does not sign in with ChatGPT.": {
		"de": "Dieser Anbieter verwendet keine ChatGPT-Anmeldung.",
		"ru": "Этот провайдер не использует вход через ChatGPT.",
	},
	"This run took too long and was stopped.": {
		"de": "Diese Ausführung hat zu lange gedauert und wurde gestoppt.",
		"ru": "Выполнение заняло слишком много времени и было остановлено.",
	},
	"This sign-in request expired. Try again.": {
		"de": "Diese Anmeldeanfrage ist abgelaufen. Versuchen Sie es erneut.",
		"ru": "Срок действия запроса на вход истёк. Повторите попытку.",
	},
	"This workspace is read-only now.": {
		"de": "Dieser Arbeitsbereich ist jetzt schreibgeschützt.",
		"ru": "Это рабочее пространство теперь доступно только для чтения.",
	},
	"Token not found.": {
		"de": "Token nicht gefunden.",
		"ru": "Токен не найден.",
	},
	"Too many sign-in attempts are in progress. Try again in a minute.": {
		"de": "Es laufen zu viele Anmeldeversuche. Versuchen Sie es in einer Minute erneut.",
		"ru": "Выполняется слишком много попыток входа. Повторите через минуту.",
	},
	"Translation failed.": {
		"de": "Übersetzung fehlgeschlagen.",
		"ru": "Не удалось выполнить перевод.",
	},
	"URL is required.": {
		"de": "URL ist erforderlich.",
		"ru": "Требуется URL.",
	},
	"Unknown OCR provider.": {
		"de": "Unbekannter OCR-Anbieter.",
		"ru": "Неизвестный OCR-провайдер.",
	},
	"Unknown timezone %q.": {
		"de": "Unbekannte Zeitzone %q.",
		"ru": "Неизвестный часовой пояс %q.",
	},
	"Unknown token scope.": {
		"de": "Unbekannter Token-Bereich.",
		"ru": "Неизвестная область действия токена.",
	},
	"Unlock": {
		"de": "Entsperren",
		"ru": "Разблокировать",
	},
	"Unlock failed.": {
		"de": "Entsperren fehlgeschlagen.",
		"ru": "Не удалось разблокировать.",
	},
	"Unlocked. Starting…": {
		"de": "Entsperrt. Wird gestartet…",
		"ru": "Разблокировано. Запуск…",
	},
	"Upload not found or expired.": {
		"de": "Upload nicht gefunden oder abgelaufen.",
		"ru": "Загрузка не найдена или устарела.",
	},
	"Upload not found or expired. Upload the PDF again.": {
		"de": "Upload nicht gefunden oder abgelaufen. Laden Sie das PDF erneut hoch.",
		"ru": "Загрузка не найдена или устарела. Загрузите PDF снова.",
	},
	"Upload not found or expired. Upload the archive again.": {
		"de": "Upload nicht gefunden oder abgelaufen. Laden Sie das Archiv erneut hoch.",
		"ru": "Загрузка не найдена или устарела. Загрузите архив снова.",
	},
	"Use a recovery code instead": {
		"de": "Stattdessen einen Wiederherstellungscode verwenden",
		"ru": "Использовать код восстановления",
	},
	"User not found.": {
		"de": "Benutzer nicht gefunden.",
		"ru": "Пользователь не найден.",
	},
	"Write this recovery code down now. It is shown once and it is the only way back in if the password is lost.": {
		"de": "Notieren Sie sich diesen Wiederherstellungscode jetzt. Er wird nur einmal angezeigt und ist der einzige Zugang, falls das Passwort verloren geht.",
		"ru": "Запишите этот код восстановления сейчас. Он показывается один раз и станет единственным способом войти, если пароль будет утерян.",
	},
	"You do not have access to this document.": {
		"de": "Sie haben keinen Zugriff auf dieses Dokument.",
		"ru": "У вас нет доступа к этому документу.",
	},
	"You have reached the maximum number of saved chats. Delete some to start a new one.": {
		"de": "Sie haben die maximale Anzahl gespeicherter Chats erreicht. Löschen Sie einige, um einen neuen zu beginnen.",
		"ru": "Достигнуто максимальное число сохранённых чатов. Удалите некоторые, чтобы начать новый.",
	},
	"accent must be a hex color like #6e2620": {
		"de": "accent muss eine Hex-Farbe wie #6e2620 sein",
		"ru": "accent должен быть цветом в формате hex, например #6e2620",
	},
	"alias is required.": {
		"de": "alias ist erforderlich.",
		"ru": "Требуется alias.",
	},
	"api_key is required.": {
		"de": "api_key ist erforderlich.",
		"ru": "Требуется api_key.",
	},
	"app_name must be 1-255 characters": {
		"de": "app_name muss 1 bis 255 Zeichen lang sein",
		"ru": "app_name должно содержать от 1 до 255 символов",
	},
	"base_url is required for a local provider.": {
		"de": "base_url ist für einen lokalen Anbieter erforderlich.",
		"ru": "Для локального провайдера требуется base_url.",
	},
	"catalog must be one of the known model catalogues, or empty.": {
		"de": "catalog muss einer der bekannten Modellkataloge oder leer sein.",
		"ru": "catalog должен быть одним из известных каталогов моделей или пустым.",
	},
	"embedding_model is required when an embedding provider is set": {
		"de": "embedding_model ist erforderlich, wenn ein Embedding-Anbieter gesetzt ist",
		"ru": "если задан провайдер эмбеддингов, требуется embedding_model",
	},
	"embeddings require %s provider": {
		"de": "Embeddings benötigen einen passenden Anbieter (%s)",
		"ru": "для эмбеддингов нужен подходящий провайдер (%s)",
	},
	"extract_model is required": {
		"de": "extract_model ist erforderlich",
		"ru": "требуется extract_model",
	},
	"extraction and research require %s provider": {
		"de": "Extraktion und Recherche benötigen einen passenden Anbieter (%s)",
		"ru": "для извлечения и исследования нужен подходящий провайдер (%s)",
	},
	"extraction_rules must be at most %d characters": {
		"de": "extraction_rules darf höchstens %d Zeichen lang sein",
		"ru": "extraction_rules: не более %d символов",
	},
	"imap_after_consume must be keep, delete or move": {
		"de": "imap_after_consume muss keep, delete oder move sein",
		"ru": "imap_after_consume должен быть keep, delete или move",
	},
	"imap_move_folder is required to move consumed messages": {
		"de": "imap_move_folder ist erforderlich, um verarbeitete Nachrichten zu verschieben",
		"ru": "чтобы перемещать обработанные письма, требуется imap_move_folder",
	},
	"imap_move_folder must differ from imap_folder": {
		"de": "imap_move_folder muss sich von imap_folder unterscheiden",
		"ru": "imap_move_folder должен отличаться от imap_folder",
	},
	"imap_security must be tls or starttls": {
		"de": "imap_security muss tls oder starttls sein",
		"ru": "imap_security должен быть tls или starttls",
	},
	"imap_skip_types cannot skip every file type": {
		"de": "imap_skip_types kann nicht alle Dateitypen überspringen",
		"ru": "imap_skip_types не может исключать все типы файлов",
	},
	"imap_skip_types must be pdf, office, image or text": {
		"de": "imap_skip_types muss pdf, office, image oder text sein",
		"ru": "imap_skip_types должен быть pdf, office, image или text",
	},
	"ingest_dir_interval_min must divide an hour (1-30 minutes) or a day (1-24 hours)": {
		"de": "ingest_dir_interval_min muss eine Stunde (1–30 Minuten) oder einen Tag (1–24 Stunden) ohne Rest teilen",
		"ru": "ingest_dir_interval_min должен делить без остатка час (1–30 минут) или сутки (1–24 часа)",
	},
	"ingest_dir_owner is not a known user": {
		"de": "ingest_dir_owner ist kein bekannter Benutzer",
		"ru": "ingest_dir_owner не является известным пользователем",
	},
	"job_id is required.": {
		"de": "job_id ist erforderlich.",
		"ru": "Требуется job_id.",
	},
	"mcp_capabilities must be edit, ocr, reprocess, upload, delete or tags": {
		"de": "mcp_capabilities muss edit, ocr, reprocess, upload, delete oder tags sein",
		"ru": "mcp_capabilities должен быть edit, ocr, reprocess, upload, delete или tags",
	},
	"near_duplicate_threshold must be between 0 and 1": {
		"de": "near_duplicate_threshold muss zwischen 0 und 1 liegen",
		"ru": "near_duplicate_threshold должен быть от 0 до 1",
	},
	"ocr_page_mode must be off, auto or always": {
		"de": "ocr_page_mode muss off, auto oder always sein",
		"ru": "ocr_page_mode должен быть off, auto или always",
	},
	"ocr_model is required for this OCR provider": {
		"de": "ocr_model ist für diesen OCR-Anbieter erforderlich",
		"ru": "для этого OCR-провайдера требуется ocr_model",
	},
	"ocr_provider_id is not a valid provider": {
		"de": "ocr_provider_id ist kein gültiger Anbieter",
		"ru": "ocr_provider_id не является допустимым провайдером",
	},
	"q is required.": {
		"de": "q ist erforderlich.",
		"ru": "Требуется q.",
	},
	"research_model is required when a research provider is set": {
		"de": "research_model ist erforderlich, wenn ein Recherche-Anbieter gesetzt ist",
		"ru": "если задан провайдер для исследования, требуется research_model",
	},
	"research_provider_id is required when a research model is set": {
		"de": "research_provider_id ist erforderlich, wenn ein Recherche-Modell gesetzt ist",
		"ru": "если задана модель для исследования, требуется research_provider_id",
	},
	"the scanned document is at the %d MB limit; save it and start another": {
		"de": "Das gescannte Dokument hat die Grenze von %d MB erreicht; speichern Sie es und beginnen Sie ein neues",
		"ru": "Отсканированный документ достиг предела в %d МБ; сохраните его и начните новый",
	},
	"unknown provider": {
		"de": "unbekannter Anbieter",
		"ru": "неизвестный провайдер",
	},
	"upload_id and page are required.": {
		"de": "upload_id und page sind erforderlich.",
		"ru": "Требуются upload_id и page.",
	},
	"upload_id is required.": {
		"de": "upload_id ist erforderlich.",
		"ru": "Требуется upload_id.",
	},
	"web search requires %s provider": {
		"de": "Die Websuche benötigt einen passenden Anbieter (%s)",
		"ru": "для веб-поиска нужен подходящий провайдер (%s)",
	},
	"worker_max_retries must be >= 0": {
		"de": "worker_max_retries muss >= 0 sein",
		"ru": "worker_max_retries должен быть >= 0",
	},
}
