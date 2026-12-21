# Changelog

## 0.1.0 (2026-12-21)


### Новые возможности

* scaffold Go gRPC backend and Vue frontend with TypeSpec, OpenAPI SDK and mise checks ([1501d36](https://github.com/galkin24/ai-for-developers-project-386/commit/1501d36cad3ef8e539ca9318c7180447d3345283))
* **server:** Запись Гостя POST /api/bookings ([#28](https://github.com/galkin24/ai-for-developers-project-386/issues/28)) ([d195213](https://github.com/galkin24/ai-for-developers-project-386/commit/d195213a4aa58f7529e93973cbf50c35acbfabcd))
* **server:** Календарь Типа встречи и модуль Бронирование ([#27](https://github.com/galkin24/ai-for-developers-project-386/issues/27)) ([225f0d2](https://github.com/galkin24/ai-for-developers-project-386/commit/225f0d2b3e075947e69bc413e8950db63ee3cf00))
* **server:** правка Типа встречи PATCH /api/admin/meeting-types/{id} ([#31](https://github.com/galkin24/ai-for-developers-project-386/issues/31)) ([2e25b4a](https://github.com/galkin24/ai-for-developers-project-386/commit/2e25b4a0ac69138b34449bb86bd1091001dd653e))
* **server:** Предстоящие встречи GET /api/admin/bookings ([#29](https://github.com/galkin24/ai-for-developers-project-386/issues/29)) ([de97a80](https://github.com/galkin24/ai-for-developers-project-386/commit/de97a80fd24974e0c877f1542db94a3ebe7b04c0))
* **server:** раздача собранного фронтенда из WEB_DIR с фолбэком SPA и порт из PORT ([#38](https://github.com/galkin24/ai-for-developers-project-386/issues/38)) ([c07b4a7](https://github.com/galkin24/ai-for-developers-project-386/commit/c07b4a7af96dc1cd7f399aedc18853d7378ef5ff))
* **server:** создание Типа встречи POST /api/admin/meeting-types ([#30](https://github.com/galkin24/ai-for-developers-project-386/issues/30)) ([5114bb5](https://github.com/galkin24/ai-for-developers-project-386/commit/5114bb53c4cfb0a70ccf64fa2412c4ceed73e551))
* **server:** тип встречи по Слагу и формат ошибок ADR-0002 ([#21](https://github.com/galkin24/ai-for-developers-project-386/issues/21)) ([5277a0a](https://github.com/galkin24/ai-for-developers-project-386/commit/5277a0a86a4aca7e7b6131e6d1938ca792004a30))
* **server:** часы сервера и APP_NOW, фейковые часы в API-тестах ([#23](https://github.com/galkin24/ai-for-developers-project-386/issues/23)) ([61200fc](https://github.com/galkin24/ai-for-developers-project-386/commit/61200fc5f7d7835680235bc524b72e3c09535faa))
* show meeting type catalog on home page ([d8e229e](https://github.com/galkin24/ai-for-developers-project-386/commit/d8e229e16c0fe72a7689a9db3750c40c07a39333)), refs [#4](https://github.com/galkin24/ai-for-developers-project-386/issues/4)
* show owner profile in home page header ([f21456b](https://github.com/galkin24/ai-for-developers-project-386/commit/f21456b4851259e6a773fd8deb09b2c073ad8add)), refs [#5](https://github.com/galkin24/ai-for-developers-project-386/issues/5)
* **web:** link meeting types to booking page stub by slug ([0cdd2da](https://github.com/galkin24/ai-for-developers-project-386/commit/0cdd2da5f8d6c7f64eebdf947f93859c85cee5a3)), refs [#6](https://github.com/galkin24/ai-for-developers-project-386/issues/6)
* **web:** Календарь Гостя на /book/:slug ([#27](https://github.com/galkin24/ai-for-developers-project-386/issues/27)) ([4a5e87e](https://github.com/galkin24/ai-for-developers-project-386/commit/4a5e87e6ae259a31f81c80bf120e4f69f8cdd3ac))
* **web:** каркас раздела Владельца /admin с вкладками ([#26](https://github.com/galkin24/ai-for-developers-project-386/issues/26)) ([b3a94e6](https://github.com/galkin24/ai-for-developers-project-386/commit/b3a94e6029f8dfd706ebdfe660c77eb9cb06de72))
* **web:** правка Типа встречи с подтверждением смены Слага ([#31](https://github.com/galkin24/ai-for-developers-project-386/issues/31)) ([31a0895](https://github.com/galkin24/ai-for-developers-project-386/commit/31a0895cdfaf17640137b45582f05a81ee33513d))
* **web:** Предстоящие встречи Владельца по дням ([#29](https://github.com/galkin24/ai-for-developers-project-386/issues/29)) ([dcde3d2](https://github.com/galkin24/ai-for-developers-project-386/commit/dcde3d2db205f06fb93998ee01e04c68dfdf4e26))
* **web:** создание Типа встречи в разделе Владельца ([#30](https://github.com/galkin24/ai-for-developers-project-386/issues/30)) ([0d9b53b](https://github.com/galkin24/ai-for-developers-project-386/commit/0d9b53b27e97e302e77c22b6430aba0220a01e66))
* **web:** форма Записи, баннер занятого Слота и подтверждение ([#28](https://github.com/galkin24/ai-for-developers-project-386/issues/28)) ([a5225ab](https://github.com/galkin24/ai-for-developers-project-386/commit/a5225ab0cf7b4d17289f34b1e8b857eb8d2bb04a))
* **web:** шапка Типа встречи на /book/:slug ([#21](https://github.com/galkin24/ai-for-developers-project-386/issues/21)) ([2f6728b](https://github.com/galkin24/ai-for-developers-project-386/commit/2f6728bb4e7f86b613b57e864b0ffd99216c2bc3))
* бронирование звонков — Календарь, Запись, раздел Владельца ([#19](https://github.com/galkin24/ai-for-developers-project-386/issues/19)) ([71382f3](https://github.com/galkin24/ai-for-developers-project-386/commit/71382f3371c69cad6d4a2960236d6daad964d73a))
* главная страница — профиль Владельца и Каталог Типов встреч ([fb188c7](https://github.com/galkin24/ai-for-developers-project-386/commit/fb188c794ea94165a6454d517c293dd6341f9e86))
* образ всего приложения по PORT и конфигурация деплоя на Render ([#38](https://github.com/galkin24/ai-for-developers-project-386/issues/38)) ([a43744f](https://github.com/galkin24/ai-for-developers-project-386/commit/a43744f996813f0bd277e9b2832fa3883144b29d))


### Исправления

* **web:** call API on same origin instead of hardcoded localhost:8080 ([03f7256](https://github.com/galkin24/ai-for-developers-project-386/commit/03f72568e45e8e2da0d55060a26076aea9392f97))
* **web:** ошибка Слота при записи видна в окне, Календарь обновляется ([#28](https://github.com/galkin24/ai-for-developers-project-386/issues/28)) ([69f94f5](https://github.com/galkin24/ai-for-developers-project-386/commit/69f94f536fd4c74950e694ba9c3ffacb1bf23451))


### Документация

* add .gitignore, project scenario, features and stack ([81e2940](https://github.com/galkin24/ai-for-developers-project-386/commit/81e2940255e0ed915219d9191fa06246fc83884b))
* add domain glossary and ADR on meeting type slugs ([e476b23](https://github.com/galkin24/ai-for-developers-project-386/commit/e476b235931f90f38180477227208078bc24c54c))
* ADR-0004 о фронтенде в Go-образе и запуск в Docker по PORT ([#38](https://github.com/galkin24/ai-for-developers-project-386/issues/38)) ([002803d](https://github.com/galkin24/ai-for-developers-project-386/commit/002803d59b4d61c444d18261348733313cf8c802))
* **adr:** ADR-0003 отложен — вход Владельца не реализован ([64fe882](https://github.com/galkin24/ai-for-developers-project-386/commit/64fe8829338a8da34b6d7c03cfd6feb0faad4551))
* **adr:** ADR-0003 отложен — вход Владельца не реализован ([#32](https://github.com/galkin24/ai-for-developers-project-386/issues/32), [#33](https://github.com/galkin24/ai-for-developers-project-386/issues/33)) ([d4bcb1d](https://github.com/galkin24/ai-for-developers-project-386/commit/d4bcb1d625929bf6b7f19c28037b074c63652cb4))
* **adr:** optional owner login, off by default ([99ae949](https://github.com/galkin24/ai-for-developers-project-386/commit/99ae949599da9b2a72f16c63636258bfeebfa96c))
* **agents:** add project layout, commands and commit convention ([8f015bc](https://github.com/galkin24/ai-for-developers-project-386/commit/8f015bcab1df68a3b13cb32c0c6f078cb0f0c464))
* **agents:** configure skills issue tracker, triage labels and domain docs ([a2fe636](https://github.com/galkin24/ai-for-developers-project-386/commit/a2fe6368c261a5744e68ae0c45e05fb9d80f1e63))
* **agents:** require ticket reference in implementation commits ([c1071d7](https://github.com/galkin24/ai-for-developers-project-386/commit/c1071d702745fbe1369fdb7e177fe44502468279))
* **agents:** require ticket reference in implementation commits ([aaa9680](https://github.com/galkin24/ai-for-developers-project-386/commit/aaa9680c76f393d0ee4b9419c2a569bed4e0dbd1))
* glossary terms and ADRs from booking design map ([883b7c6](https://github.com/galkin24/ai-for-developers-project-386/commit/883b7c6fc34d2ca24ffa7bc95c3fe8b992c1099b))
* **glossary:** add Рабочие часы term ([8799812](https://github.com/galkin24/ai-for-developers-project-386/commit/8799812361cb6a8f4870191027e4d2f2d85fd640))
* **glossary:** Запись keeps Тип встречи as of booking ([f5228cc](https://github.com/galkin24/ai-for-developers-project-386/commit/f5228cc9ba8654cc0dddb26491606c8eb68a5c67))
* mise run gen, генерируемые пути и новый эндпоинт ([#21](https://github.com/galkin24/ai-for-developers-project-386/issues/21)) ([0572093](https://github.com/galkin24/ai-for-developers-project-386/commit/05720937e7c777e55ddc86b1a1d60be4853c7a43))
* redefine Слот and record error format ADR ([8844649](https://github.com/galkin24/ai-for-developers-project-386/commit/88446498f927a9553f8083e013e5e44278d4497a))
* деплой на Render и подключение Render MCP ([#39](https://github.com/galkin24/ai-for-developers-project-386/issues/39)) ([8c95add](https://github.com/galkin24/ai-for-developers-project-386/commit/8c95add84141baf2e9f436623f77bb26dc0145be))
* публичная ссылка на Render и подключение Render MCP ([#39](https://github.com/galkin24/ai-for-developers-project-386/issues/39)) ([92392b8](https://github.com/galkin24/ai-for-developers-project-386/commit/92392b88658174d62514e3cfc1ce155ad6303254))


### Тесты

* **server:** проверка пустых Слотов выходного без учёта пробелов JSON ([b0e8ed2](https://github.com/galkin24/ai-for-developers-project-386/commit/b0e8ed2aecafce2d692d90673fe84726d3c95cf3))
* **web:** Playwright-сценарии и mise run e2e в mise run check ([#25](https://github.com/galkin24/ai-for-developers-project-386/issues/25)) ([d354364](https://github.com/galkin24/ai-for-developers-project-386/commit/d35436435b98063ea4768a5c90f99cae7db9e239))
* **web:** браузерный сценарий Календаря в поясе не по Москве ([#27](https://github.com/galkin24/ai-for-developers-project-386/issues/27)) ([a8688d6](https://github.com/galkin24/ai-for-developers-project-386/commit/a8688d667440d6d65981cd6600fc8c2e1d7185bd))
* **web:** сквозной сценарий Гостя от Каталога до подтверждения и Предстоящих встреч ([#29](https://github.com/galkin24/ai-for-developers-project-386/issues/29)) ([67c210d](https://github.com/galkin24/ai-for-developers-project-386/commit/67c210d4fd20da3a6b83dc9a7dc22c342c01e7f3))
* **web:** сквозной сценарий Гостя по заданию ([#29](https://github.com/galkin24/ai-for-developers-project-386/issues/29)) ([293b4a4](https://github.com/galkin24/ai-for-developers-project-386/commit/293b4a46c3d8b8daaa3106985903c74fafe336ec))
* **web:** созданный Тип встречи открывается с Календарём ([#30](https://github.com/galkin24/ai-for-developers-project-386/issues/30)) ([28b8ee4](https://github.com/galkin24/ai-for-developers-project-386/commit/28b8ee43debfcffed9f920041b6c47df0bc3c225))
* **web:** термин «раздел Владельца» в e2e Предстоящих встреч ([#29](https://github.com/galkin24/ai-for-developers-project-386/issues/29)) ([c67f783](https://github.com/galkin24/ai-for-developers-project-386/commit/c67f783eeec771ca8d5224505414eea368c29784))


### Рефакторинг

* address code review of home page ([64e9b86](https://github.com/galkin24/ai-for-developers-project-386/commit/64e9b86c2807a5fb1489ba7b9e336a454cdaefce))
* **server:** extract gRPC and gateway assembly for in-process HTTP tests ([359f078](https://github.com/galkin24/ai-for-developers-project-386/commit/359f078875f1f53397a14c0975e63b1ecca3404d)), refs [#2](https://github.com/galkin24/ai-for-developers-project-386/issues/2)
* **server:** общие поиск и проверка Слага в хранилище Каталога ([f448942](https://github.com/galkin24/ai-for-developers-project-386/commit/f4489424ce3c0b50678bcaa344c95ce76c3bfec1))
* **server:** тексты ошибок из констант и общий 404 Типа встречи ([abb85fc](https://github.com/galkin24/ai-for-developers-project-386/commit/abb85fc77d148f2d39156abfe53f4959a954affb))
* **web:** route pages through vue-router ([4796c2b](https://github.com/galkin24/ai-for-developers-project-386/commit/4796c2bf9d9b33fdbc9d68d9b1041668cd8273c3)), refs [#3](https://github.com/galkin24/ai-for-developers-project-386/issues/3)
* **web:** общая сетка дней для Календаря и Предстоящих встреч ([5c4e65c](https://github.com/galkin24/ai-for-developers-project-386/commit/5c4e65c0bd83a6c9467be3e3cbfa76a6904909dc))
* **web:** общее поле формы для Записи и Типа встречи ([85f4c07](https://github.com/galkin24/ai-for-developers-project-386/commit/85f4c073af23b104daee1b7417e45a9dd9fc5254))


### Сборка

* add GitHub CLI to mise tools ([4417b88](https://github.com/galkin24/ai-for-developers-project-386/commit/4417b88152605e874c1420177cbe8326f511fb94))
* Docker-образ сервиса и Hurl-сценарии вместо smoke.sh ([#24](https://github.com/galkin24/ai-for-developers-project-386/issues/24)) ([5896390](https://github.com/galkin24/ai-for-developers-project-386/commit/5896390ec86db3eb283791c0129c775eee64f00b))
* **docker:** версия Go для образа берётся из mise.toml ([#24](https://github.com/galkin24/ai-for-developers-project-386/issues/24)) ([96fecbe](https://github.com/galkin24/ai-for-developers-project-386/commit/96fecbe4a7155682becf23cf51786475da7651eb))
* **docker:** образ всего приложения, docker build . без аргументов и smoke с PORT ([#38](https://github.com/galkin24/ai-for-developers-project-386/issues/38)) ([92d4c84](https://github.com/galkin24/ai-for-developers-project-386/commit/92d4c842b0d070fe21a81375d44a5b9d67fb76b4))
* **mise:** закрепить версию jq для check:release ([#22](https://github.com/galkin24/ai-for-developers-project-386/issues/22)) ([3d9c44b](https://github.com/galkin24/ai-for-developers-project-386/commit/3d9c44bcf640913dad3a4b419361784a8cff6e12))
* **smoke:** Hurl из Docker-образа вместо бинарника mise ([#24](https://github.com/galkin24/ai-for-developers-project-386/issues/24)) ([47178b4](https://github.com/galkin24/ai-for-developers-project-386/commit/47178b4db220c28c6008a35b0cb027dc848e4777))
* генерация одной командой mise run gen, проверка новых файлов ([#21](https://github.com/galkin24/ai-for-developers-project-386/issues/21)) ([ab66685](https://github.com/galkin24/ai-for-developers-project-386/commit/ab666853668f3d528c2ac894b0ee6adcee61787e))


### CI

* release-please для единого релиза сервиса ([#22](https://github.com/galkin24/ai-for-developers-project-386/issues/22)) ([fc3b577](https://github.com/galkin24/ai-for-developers-project-386/commit/fc3b577e98e56bfd71ad7cad7cf5d1392afd70d2))


### Служебное

* **deploy:** MCP-сервер Render и Blueprint бесплатного веб-сервиса ([#39](https://github.com/galkin24/ai-for-developers-project-386/issues/39)) ([2f3b088](https://github.com/galkin24/ai-for-developers-project-386/commit/2f3b08827de7931bc928e4994708ae152cb24fcf))
* ignore tmp directory ([6504950](https://github.com/galkin24/ai-for-developers-project-386/commit/6504950f99b950883c2cc23fc1236e5d24c9cc67))
* install mattpocock/skills for Claude Code ([9e64e84](https://github.com/galkin24/ai-for-developers-project-386/commit/9e64e84c35d8693b8d081f6bce09a00678be0f44))
* **server:** set default owner name to Галкин Алексей ([0b4d0f0](https://github.com/galkin24/ai-for-developers-project-386/commit/0b4d0f024c8a26b1cd66a8f59eca4eb4c652b110))
