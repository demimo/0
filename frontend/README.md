# Flutter Web

Скопируйте `.env.example` в `.env`. Укажите в `BACKEND_API_URL` адрес API, доступный из браузера. Настройки из этого файла попадут в клиентскую сборку.

Запуск из каталога `frontend`

```sh
flutter pub get
flutter run -d chrome --web-port 3000
```

Адрес фронтенда должен совпадать с `FRONTEND_ORIGIN` из [настроек API](../backend/README.md).

Для проверки используйте `flutter analyze` и `flutter test`.
