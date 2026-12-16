# URL Shortener

Учебный HTTP-сервис сокращения ссылок на Go. Использует только стандартную библиотеку, хранит данные в памяти и определяет пользователей по cookie с подписью HMAC-SHA256.

## Требования и запуск

Go 1.22 или новее. Из корня репозитория:

```sh
go run ./cmd/shortener
```

Сервер доступен по адресу http://localhost:8080. Остановка: Ctrl+C.

## API

| Метод | Путь | Результат |
|---|---|---|
| POST | /api/shorten | 201, JSON с result; 400 при ошибке ввода |
| GET | /{id} | 307, Location; 404 для неизвестного ID |
| GET | /api/user/urls | 200, JSON со ссылками; 204 без ссылок; 401 при некорректном формате cookie |

Примеры для Bash / Git Bash:

```sh
curl -i -c cookies.txt -H 'Content-Type: application/json' -d '{"url":"https://example.com/some/long/path"}' http://localhost:8080/api/shorten
curl -i http://localhost:8080/1
curl -i -b cookies.txt http://localhost:8080/api/user/urls
curl -i http://localhost:8080/api/user/urls
curl -i -b 'user_id=' http://localhost:8080/api/user/urls
```

Первый запрос в новом процессе возвращает `{"result":"http://localhost:8080/1"}`. При повторном запуске примеров используйте ID из фактического ответа.

## Реализация

- `cmd/shortener`: запуск сервера.
- `internal/app`: HTTP-маршруты, валидация URL и JSON.
- `internal/auth`: случайный 128-битный ID, HMAC-SHA256, проверка через hmac.Equal.
- `internal/storage`: две map, защищённые sync.RWMutex; счётчик base36 для коротких ID.

Cookie имеет формат `userID:signature`, флаги HttpOnly и SameSite=Lax. Отсутствующая cookie или неверная подпись приводят к созданию нового пользователя. Для GET /api/user/urls пустая cookie или некорректный формат дают 401. Для POST /api/shorten любая невалидная cookie заменяется.

## Тестирование

```sh
go test ./...
go test -race ./...
go vet ./...
```

Тесты покрывают создание ссылок, редиректы, неизвестные ID, cookie, подделку подписи, изоляцию пользователей, пустые списки, ошибочные запросы и конкурентное хранение.

## Ограничения

Данные исчезают после остановки процесса. Короткие ID предсказуемы и публичны. Ключ подписи хранится в коде только для учебного задания. Для production нужны секрет из окружения, HTTPS и Secure-cookie, постоянное хранилище и ограничения частоты запросов. Принимаются только абсолютные HTTP/HTTPS URL.
