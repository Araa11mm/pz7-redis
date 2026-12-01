\# Практическое занятие №7 — Redis и TTL



\*\*Студент:\*\* Нерсисян Арам Овикович  

\*\*Группа:\*\* ЭФМО-01-26  

\*\*Дисциплина:\*\* Технологии индустриального программирования  

\*\*Дата выполнения:\*\* 01.12.2026



\## Цель работы



Подключить Redis к Go-приложению, реализовать сохранение и чтение

значений, проверку TTL и автоматическое удаление ключей.



\## Что такое Redis и TTL



Redis — хранилище данных по принципу «ключ–значение».

В этой работе в Redis сохраняются строки.



TTL (Time-To-Live) — время жизни ключа. После его истечения

Redis автоматически удаляет ключ. В приложении TTL равен 10 секундам.

Повторное сохранение ключа обновляет его значение и устанавливает TTL заново.



Redis можно использовать для кэширования результатов запросов к PostgreSQL:

повторные обращения обслуживаются из кэша, снижая нагрузку на основную БД.

В данном проекте реализованы базовые операции кэша; PostgreSQL не используется.



\## Окружение



\- Windows и PowerShell.

\- Ubuntu в WSL.

\- Go 1.27.2.

\- Redis 8.0.5.

\- github.com/redis/go-redis/v9 v9.24.1.



\## Структура проекта



```text

pz7-redis/

├── cmd/

│   └── server/

│       └── main.go

├── internal/

│   └── cache/

│       └── cache.go

├── .gitignore

├── go.mod

├── go.sum

└── README.md

```



\## Установка и запуск Redis



Команды выполняются в Ubuntu:



```bash

sudo apt update

sudo apt install redis-server -y

sudo service redis-server start

redis-cli ping

```



Ожидаемый ответ:



```text

PONG

```



Если Ubuntu закрыта, её можно открыть из PowerShell:



```powershell

wsl -d Ubuntu

```



\## Запуск приложения



В Windows PowerShell перейти в папку проекта:



```powershell

cd $HOME\\pz7-redis

go mod tidy

go run ./cmd/server

```



По умолчанию Redis доступен по адресу `localhost:6379`,

HTTP-сервер — по адресу `http://localhost:8080`.



При необходимости адрес Redis можно изменить перед запуском:



```powershell

$env:REDIS\_ADDR = "localhost:6379"

go run ./cmd/server

```



При старте приложение проверяет соединение командой PING.

Клиент Redis закрывается при выходе из функции запуска.



\## Маршруты



| Метод | Маршрут | Назначение |

|---|---|---|

| GET | /set?key=test\&value=hello | Сохранить строку с TTL 10 секунд |

| GET | /get?key=test | Прочитать значение |

| GET | /ttl?key=test | Получить оставшееся время жизни |



Ответы возвращаются как `text/plain; charset=utf-8`.



\## Проверка сохранения, чтения и TTL



В отдельном PowerShell выполнить весь блок сразу,

пока время жизни ключа не истекло:



```powershell

curl.exe -i "http://localhost:8080/set?key=test\&value=hello"

curl.exe -i "http://localhost:8080/get?key=test"

curl.exe -i "http://localhost:8080/ttl?key=test"

```



Ожидаемые результаты:



\- `/set`: HTTP 200, `OK: test=hello (TTL 10s)`.

\- `/get`: HTTP 200, `VALUE: test=hello`.

\- `/ttl`: HTTP 200 и оставшийся TTL, например `8s`.



\## Проверка истечения TTL



После сохранения ключа выполнить:



```powershell

Start-Sleep -Seconds 11

curl.exe -i "http://localhost:8080/get?key=test"

curl.exe -i "http://localhost:8080/ttl?key=test"

```



Оба запроса возвращают HTTP 404 и `key not found`.



\## Проверка обязательных параметров



```powershell

curl.exe -i "http://localhost:8080/set?key=test"

curl.exe -i "http://localhost:8080/get"

curl.exe -i "http://localhost:8080/ttl"

```



Все три запроса возвращают HTTP 400.



\## Обработка ошибок



\- HTTP 400 — отсутствуют обязательные параметры.

\- HTTP 404 — ключ отсутствует или удалён после истечения TTL.

\- HTTP 405 — метод запроса не поддерживается маршрутом.

\- HTTP 500 — ошибка обращения к Redis.



Отсутствующий ключ распознаётся через `redis.Nil`.

Для операций используется контекст с таймаутом 3 секунды.

Подробности ошибок Redis записываются в журнал сервера.



Если ключ существует без срока действия, `/ttl` возвращает

HTTP 200 и сообщение `no expiration`.

Сам маршрут `/set` всегда устанавливает TTL 10 секунд.



\## Форматирование, проверка и сборка



Выполнить из корня проекта:



```powershell

go fmt ./...

go vet ./...

go build -o pz7-redis.exe ./cmd/server

```



Исполняемый файл и локальные настройки исключаются из Git через `.gitignore`.



\## Результат



Реализован HTTP-сервер с операциями SET, GET и TTL.

Проверены сохранение строки, чтение значения, уменьшение TTL,

удаление ключа после истечения срока и обработка неверных запросов.

