# Контракт Go ↔ Android

| Область | Android 4.3.2 и старое ядро | Android 6.0.0-mvp.1 и ядро 5.1.0-p1 |
|---|---|---|
| Запуск и остановка | Старые mobile bindings | `Mobile.start`, `Mobile.startTunnel`, `Mobile.stop` через `ProxyEngine`. |
| События | Legacy CAPTCHA lifecycle | `EventSink.onState`, `onLog`, `onVKAuthRequired`, `onVKCookiesUpdated`. Фильтрация событий по текущей сессии. |
| Авторизация | Anonymous VK Calls | `setVKSession`, `clearVKSession`, `cancelVKAuth` и Keystore на Android. |
| Провайдер | Поле `vkLink` в профиле | `callLink` с чтением старого ключа и выбором Авто / VK Calls / WorkSpace. |
| DTLS pin | CLI и share URI форка | `dtlsFingerprint` в JSON и профиле, `fp` в share URI и `-dtls-fingerprint` в CLI. |
| Сервер | Встроенный скрипт старого протокола | Проверенный установщик той же версии форка, что и AAR. |

Bindings собираются через gomobile под `com.freeturn.core`. Android логирует отредактированную команду и получает runtime-версию через `Mobile.version()`.
