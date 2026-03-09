# AI Service

```
    _    ___       ____                  _          
   / \  |_ _|     / ___|  ___ _ ____   _(_) ___ ___ 
  / _ \  | |_____\___ \ / _ \ '__\ \ / / |/ __/ _ \
 / ___ \ | |_____|___) |  __/ |   \ V /| | (_|  __/
/_/   \_\___|    |____/ \___|_|    \_/ |_|\___\___|
```

An AI-Service created for Wilma.

## Setup

This project requires Go version 1.24.2.

Run

```bash
go mod tidy
```

to install the required dependencies

## Development

### Build Docker Image

```bash
docker build -t ai-service:latest .
```

### Run RabbitMQ (Required)

```bash
sudo docker run --rm -d \
  --name rabbitmq \
  --network host \
  -e RABBITMQ_DEFAULT_USER=admin \
  -e RABBITMQ_DEFAULT_PASS=admin \
  rabbitmq:3.13-alpine
```

### Run AI Service with Ollama

```bash
sudo docker run --rm -it \
  --name ai-service \
  --network host \
  -e PROVIDER_TYPE=ollama \
  -e PROVIDER_BASE_URL=http://127.0.0.1:11434 \
  -e PROVIDER_MODEL=llama3.2 \
  -e RABBITMQ_URL=amqp://admin:admin@127.0.0.1:5672/ \
  -e RABBITMQ_QUEUE=ai_prompts \
  ai-service:latest
```

### Run AI Service with ChatGPT/OpenAI

```bash
sudo docker run --rm -it \
  --name ai-service \
  --network host \
  -e PROVIDER_TYPE=openai \
  -e PROVIDER_BASE_URL=https://api.openai.com/v1 \
  -e PROVIDER_MODEL=gpt-4-turbo \
  -e PROVIDER_API_KEY=sk-your-openai-api-key \
  -e RABBITMQ_URL=amqp://admin:admin@127.0.0.1:5672/ \
  -e RABBITMQ_QUEUE=ai_prompts \
  ai-service:latest
```

### Environment Configurations

#### Ollama Configuration

```bash
PROVIDER_TYPE=ollama
PROVIDER_BASE_URL=http://127.0.0.1:11434
PROVIDER_MODEL=llama3.2
RABBITMQ_URL=amqp://admin:admin@127.0.0.1:5672/
RABBITMQ_QUEUE=ai_prompts
```

#### ChatGPT/OpenAI Configuration

```bash
PROVIDER_TYPE=openai
PROVIDER_BASE_URL=https://api.openai.com/v1
PROVIDER_MODEL=gpt-4-turbo
PROVIDER_API_KEY=sk-your-openai-api-key
RABBITMQ_URL=amqp://admin:admin@127.0.0.1:5672/
RABBITMQ_QUEUE=ai_prompts
```

## How to use

This service is meant to be used in conjunction with [RabbitMQ](https://www.rabbitmq.com/).

The communication should be structured as follows:
