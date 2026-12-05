# Отчёт о проверках FreeTurn 5.1.0-p1 и Android 6.0.0-mvp.1

| ID | Команда или сценарий | Окружение | Статус | Результат |
|---|---|---|---|---|
| CORE-01 | `go test -ldflags=-checklinkname=0 -count=1 ./...` | Linux amd64, Go 1.27.4 | PASS | Все пакеты ядра. |
| CORE-02 | `go test -race -ldflags=-checklinkname=0 -count=1 ./...` | Linux amd64 | PASS | Включая жизненный цикл, replay, provider и relay. |
| CORE-03 | `go vet ./...`, `go mod verify`, `govulncheck ./...` | Linux amd64 | PASS | Модули проверены, известных достижимых уязвимостей анализатор не сообщил. |
| CORE-04 | `go test -race -count=5 -run TestLoopbackTURNAllocation -v ./internal/transport/turndial` | Локальный TURN Pion | PASS | UDP и TCP transport, точный двусторонний payload, освобождение allocations. |
| CORE-05 | `python3 scripts/tests/relay_smoke.py` | Два локальных процесса с RTP и DTLS | PASS | Финальный код прошёл UDP и TCP по 20 циклов. |
| CORE-06 | `python3 scripts/tests/relay_smoke.py --mode udp --cycles 50 --seconds 1800` | Сборка ядра `bc8fced` | PASS | 50 запусков и остановок, 30 минут контрольного UDP payload. |
| CORE-07 | Проверка смешанных версий | Локальный сервер 3.4.1 и transport probe | FAIL | Новый клиент не получает подтверждение Client ID от 3.4.1. Старый UDP transport probe работал с обоими серверами. |
| CORE-08 | `bats scripts/tests/install.bats` | Локальный Bash | PASS | 37 проверок штатного install.sh. |
| CORE-09 | Независимая повторная сборка AAR и `cmp` | Go 1.27.4, JDK 17.0.21.1, NDK 28.2 | PASS | Побайтовое совпадение при одном абсолютном пути исходников. При переносе рабочего дерева gomobile меняет встроенный путь модуля в ELF. |
| CORE-10 | `TestDirectMobileLifecycle` и повторный полный race-прогон | Мобильный Go API, DTLS loopback | PASS | 50 Start/Stop с идемпотентной остановкой и 20 Reconnect внутри активной сессии. |
| ANDROID-01 | `testDebugUnitTest` | Linux, JDK 17, собственный AAR | PASS | 132 теста, включая старый профиль и явную версию сервера. |
| ANDROID-02 | TCP из приложения через JNI | Android 15 API 35 x86_64, собственный AAR и локальный сервер | PASS | Импорт профиля, точный ответ TCP echo, передача после отключения Wi-Fi, остановка соединения через UI. |
| ANDROID-03 | Запуск опубликованного APK 4.3.2 для проверки обновления | Android 15 x86_64 с ARM-трансляцией | BLOCKED | Старый APK завершился с SIGILL. Legacy-профиль прошёл unit-проверку, а установка обновления с реальными данными требует совместимого устройства. |
| ANDROID-04 | `lintDebug`, release Kotlin и javac | JDK 17.0.21.1, Gradle 9.5.1 | PASS | lint завершился с 0 ошибок и 33 предупреждениями. Типовой release-код скомпилирован. |
| ANDROID-05 | `fetchFreeturnAar` с неверным ожидаемым SHA-256 | Локальный AAR | PASS | Gradle остановил задачу на несовпадении суммы. |
| ANDROID-06 | `assembleDebug assembleRelease`, проверка APK | Собственный ARM AAR | PASS | ARM64 и ARMv7, versionCode 60000, minSdk 24, выравнивание APK, подпись, совпадение встроенной библиотеки после strip и установщика по SHA-256. |
| LIVE-01 | WorkSpace с разрешённым гостевым доступом | Разрешённая встреча, тестовый сервер | BLOCKED | Требуется приглашение и тестовое окружение. |
| LIVE-02 | VK Calls с веб-сессией | Тестовый аккаунт, звонок, сервер | BLOCKED | Требуются аккаунт и интерактивная авторизация владельца тестовой сессии. |
| LIVE-03 | Ручная CAPTCHA WorkSpace | Встреча с challenge | BLOCKED | Подтверждён терминальный отказ. Нужен поддерживаемый провайдером возврат результата ручной проверки, чтобы продолжить попытку. |
| LIVE-04 | VPN/WireGuard, SOCKS5, DNS и обновление на устройстве | Устройство и выделенный сервер | NOT RUN | Проверка Android direct TCP не заменяет эти режимы. |

Сценарии CORE-01, CORE-02, CORE-04 и CORE-08 выполнялись локально. Пайплайны GitHub Actions подготовлены к отправке веток. Ссылки на реальные звонки, cookies, TURN credentials и ключи в отчёт не включены.

## Измерения на loopback

Финальные Linux amd64 бинарники передали по 100 payload по 128 байт с RTP и DTLS в каждом режиме. Измерения сделаны на том же хосте, где шла сборка Android.

| Режим | Первый ответ | Медиана RTT | P95 RTT | RSS клиента | Открытые FD |
|---|---:|---:|---:|---:|---:|
| UDP | 1,25 с | 13,62 мс | 27,17 мс | 21,83 МиБ | 7 |
| TCP | 1,57 с | 14,86 мс | 34,54 мс | 20,27 МиБ | 8 |

Все 200 ответов совпали с отправленными. Это локальные замеры direct-транспорта. Live TURN-производительность и сопоставимое сравнение со старым VK flow остаются непроверенными.

## Сборочные ревизии

- Go-форк, ветка `migration/core-5.1-mvp`. Бинарники и AAR собраны из `ce021494cda1f7a61f2d03f33945716d609c8c3d`. История последующих коммитов содержит тесты, документацию и CI.
- Android-форк, ветка `migration/android-core-5.1-mvp`. ARM APK собраны с AAR 5.1.0-p1 из Android SHA `4dccb4a32abcf3b5eac730d0fb156d9dc4c63795`. Проверка UI и TCP на x86_64 выполнялась из предшествующего SHA `ac98b47`.
- Основные изменения внесены в провайдеры VK и WorkSpace, мобильную обвязку, RTP-кодеки, DTLS-транспорт, Android-адаптер, хранилище VK, импорт профилей, конфигурацию Gradle и CI.

Файлы выдачи находятся в каталоге `artifacts/` рядом с обоими репозиториями. В `checksums.txt` записаны SHA-256, в `build-metadata.json` указаны размеры, сборочные SHA и версии инструментов. Локальные release APK подписаны существующим ключом, отпечаток которого совпадает с опубликованным APK 4.3.2.
