# Reddit Clone

Backend API сервиса для создания постов и комментариев (аналог Reddit).

## Стек технологий

- **Язык:** Go (Golang)
- **База данных:** PostgreSQL
- **Инфраструктура:** Docker, Docker Compose

## Клонирование репозитория
```
git clone https://github.com/evakaiing/redditclone.git
cd redditclone
```

## Конфигурация

Перед запуском создайте файл `.env` в корне проекта на основе примера `.env.example` или выполните команду:
```
mv .env.example .env
```

## Запуск через Docker

Сборка и запуск контейнеров приложения и базы данных:

```
docker-compose up -d
```
*или*

```
make build
```

Приложение будет доступно по адресу: `http://localhost:8080` (или порт, указанный в .env)

Остановка контейнеров:
```
docker-compose down
```

*Для остановки контейнера и удаления всех данных можете выполнить команду:*
```
make clean
```