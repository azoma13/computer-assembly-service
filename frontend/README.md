# BuildLab

Русскоязычный интерфейс сервиса сборки компьютеров на React, Vite и CSS.

## Запуск с бэкендом

Из корня репозитория выполните `docker compose up --build -d` и откройте `http://localhost:3000`. Запросы к API проходят через Nginx в сервис `order`. Порт интерфейса на хосте задаётся переменной `FRONTEND_PORT`.

## Локальная разработка

Понадобятся Node.js 20.19+ из ветки 20.x либо Node.js 22.12+ и запущенный HTTP-сервис `order` с подключёнными `component` и `payment`.

Из корня репозитория:

```bash
cd frontend
npm ci
npm run dev
```

Откройте [http://localhost:5173](http://localhost:5173). По умолчанию Vite направляет запросы `/api` к `http://127.0.0.1:8080`. Для другого порта или хоста скопируйте `.env.example` в `.env.local` и укажите `API_PROXY_TARGET`.

```bash
npm run build
npm run preview
```

Готовые файлы будут в `dist/`. При размещении на статическом сервере настройте прокси для `/api` либо задайте `VITE_API_URL` перед сборкой. `VITE_API_URL` — адрес бэкенда для браузера, например `https://api.example.com`. При раздельных доменах API должен разрешать запросы с домена интерфейса.

## Сценарии

| Раздел | Доступные действия |
| --- | --- |
| Каталог | Поиск, фильтры по всем полям HTTP API, постраничный просмотр, карточки с характеристиками и добавление в сборку. |
| Управление | Создание, редактирование и удаление комплектующих, включая производителя, остаток, габариты, теги и типизированные характеристики. |
| Моя сборка | Просмотр и изменение черновика, предварительный итог и оформление заказа. Для оформления укажите название длиной от 1 до 120 символов и UUID покупателя. |
| Заказы | Поиск по части названия среди заказов текущего покупателя, просмотр состава, статуса и платежа, изменение состава и удаление заказа до оплаты, демонстрационная оплата картой, через СБП или наличными. В редакторе состава доступны фильтры каталога и отбор выбранных или невыбранных позиций. |

Черновик сборки, UUID покупателя и список недавно открытых заказов сохраняются в текущем браузере. Поиск запрашивает заказы на сервере, а ссылки на детали используют UUID заказа.

Цены отображаются в рублях. При оформлении окончательную сумму рассчитывает бэкенд. Платёжный сервис имитирует подтверждение оплаты.

## Иллюстрация

Обложка `public/pc-hero.webp` создана встроенным imagegen со следующим промптом.

> Use case: product-mockup. Asset: background image for a Russian PC configurator dashboard hero. Photorealistic dark gunmetal gaming desktop computer tower, three-quarter view, tempered glass, modern clean geometric case with visible motherboard and graphics card, three subtle emerald and mint LED fans. Position the tower in the right quarter of the scene, filling the height, with ample extremely dark almost black green negative space across the left 55 percent for HTML copy. Wide landscape 3:2 crop, clean high end hardware studio product photography, metallic detail, restrained green rim light, atmospheric dark gradient background. No lettering, no logos, no humans, no watermarks, no other objects.
