# Инвентаризация патчей

| Изменение | SHA | Область | Решение |
|---|---|---|---|
| DTLS pin, постоянный сертификат, закрытые права, anti-replay | `45ae660` | config, session, server, DTLS, wire, desktop store | PORT с тестами; upstream не содержит окно форка |
| Отдельная публикация VK Calls AAR и тег GoReleaser | `8c4d007`, `69273a0`, `d6f6349` | CI | OBSOLETE для старого тега; сборка нового AAR без публикации |
| Импорт iOS профиля и Darwin utun | `189068a` | config, mobile, AWG | PORT |
| Настройки и показатели iOS extension | `1521e29`, `8e89e5c` | mobile | PORT |
| QUIC policy iOS | `03a2a84` | mobile, AWG | PORT |
| PIN, серверные скрипты, подписывание, updater | `ca96e70`, `0cc4b7b`, `b2b4297`, `e3a67fc`, `bd51309` | Android | KEEP на ветке владельца, адаптация к новому ядру |
| Анонимный VK Calls | исходный snapshot | provider VK | OBSOLETE, использовать веб-сессию |
