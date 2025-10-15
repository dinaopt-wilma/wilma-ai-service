FROM golang:1.24.2-alpine AS build

WORKDIR /app

COPY . .

RUN go mod tidy

RUN go build -o ai-service .

FROM alpine:latest

ENV RABBITMQ_URL=amqp://guest:guest@172.17.0.1:5672/
ENV RABBITMQ_QUEUE=ai_prompts

ENV PROVIDER_TYPE=openai
ENV PROVIDER_MODEL=gpt-4o-2024-08-06

WORKDIR /root

COPY --from=build /app/ai-service .

CMD ["./ai-service"]
