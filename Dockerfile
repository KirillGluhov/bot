# Используем официальный Go образ
FROM golang:1.25-alpine

# Устанавливаем рабочую директорию
WORKDIR /app

# Копируем go.mod и go.sum (если есть)
COPY go.mod go.sum ./

# Загружаем зависимости
RUN go mod download

# Копируем исходный код
COPY . .

# Собираем бинарник
RUN go build -o bot .

# Запуск бота
CMD ["./bot"]