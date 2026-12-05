# Сборка FreeTurn 5.1.0-p1

Используйте ветку `migration/core-5.1-mvp`. Для сборки нужны Go 1.27.4, JDK 17, Android SDK Platform 37.0, NDK 28.2.13676358 и gomobile `v0.0.0-20261117202452-47699113848a`. Укажите корни JDK и SDK в `JAVA_HOME` и `ANDROID_HOME`, а каталог NDK в `ANDROID_NDK_HOME`. Каталог с бинарниками Go должен быть в `PATH`.

```bash
go install golang.org/x/mobile/cmd/gomobile@v0.0.0-20261117202452-47699113848a golang.org/x/mobile/cmd/gobind@v0.0.0-20261117202452-47699113848a
mkdir -p dist
for name in client server; do
  go build -trimpath -ldflags "-s -w -checklinkname=0 -X main.version=v5.1.0-p1" -o "dist/$name" "./cmd/$name"
done
gomobile bind -target android/arm64,android/arm -androidapi 24 -javapkg com.freeturn.core -trimpath \
  -ldflags "-s -w -checklinkname=0 -X github.com/samosvalishe/free-turn-proxy/mobile.version=v5.1.0-p1" \
  -o dist/freeturn.aar ./mobile
cp scripts/install.sh dist/
(cd dist && sha256sum freeturn.aar install.sh client server > checksums.txt)
unzip -tq dist/freeturn.aar
```

Android использует `dist/freeturn.aar`, `dist/install.sh` и `dist/checksums.txt`. Скопируйте все три файла в `app/libs` соседнего репозитория и запустите Gradle с `-PfreeturnAar=local`. Для эмулятора ABI x86_64 употребите `-target android/amd64`, отдельную папку вывода с такими же именами файлов и `-PfreeturnEmulator=true`.

Штатные тесты доступны локально.

```bash
go mod verify
go vet ./...
go test -ldflags=-checklinkname=0 -count=1 ./...
go test -race -ldflags=-checklinkname=0 -count=1 ./...
go test -coverprofile=coverage.out -ldflags=-checklinkname=0 ./...
python3 scripts/tests/relay_smoke.py
python3 scripts/tests/relay_smoke.py --mode udp --cycles 50 --seconds 1800
bats scripts/tests/install.bats
```

При публикации владелец отправляет ветки, открывает PR и отдельно запускает выпуск. До этого можно передать артефакт `freeturn-migration-core` из CI в Android CI через `core_run` и `core_sha`. После успешных live-тестов владелец создаёт тег ядра `v5.1.0-p1`, проверяет собственные AAR, installer, серверные бинарники, имена ассетов и манифест SHA-256, затем создаёт тег Android `v6.0.0-mvp.1`.

```bash
git push -u origin migration/core-5.1-mvp
gh pr create --base main --head migration/core-5.1-mvp
```

Gomobile сохраняет абсолютный путь checkout в метаданных Go библиотеки. Для побайтового сравнения AAR повторяйте сборку с тем же путём checkout и теми же версиями инструментов. Побайтовое совпадение подтверждено повторной локальной сборкой из одного каталога.
