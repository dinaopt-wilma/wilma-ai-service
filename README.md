# Wilma AI Service

```
__        ___ _
\ \      / (_) |_ __ ___   __ _
 \ \ /\ / /| | | '_ ` _ \ / _` |
  \ V  V / | | | | | | | | (_| |
   \_/\_/  |_|_|_| |_| |_|\__,_|
    _    ___     ____                  _
   / \  |_ _|   / ___|  ___ _ ____   _(_) ___ ___
  / _ \  | |____\___ \ / _ \ '__\ \ / / |/ __/ _ \
 / ___ \ | |_____|__) |  __/ |   \ V /| | (_|  __/
/_/   \_\___|   |____/ \___|_|    \_/ |_|\___\___|
```

This is the Wilma AI Service, ready to assist!

> **Maintenance status:** This repository is no longer actively maintained. Last updated in November 2026.

Funded by the European Union and the State of North Rhine-Westphalia
(EFRE/JTF NRW 2021–2027). See [Funding notice](#funding-notice) for details.

Part of **Wilma**, a tool for conducting double materiality assessment and acting on
the results. Wilma helps organisations identify the sustainability topics that
matter most to them, in a participatory way, for ESRS reporting and voluntary
reports according to the voluntary standard (VS) alike.

This repo holds the optional AI assistance of Wilma. It answers prompts received via RabbitMQ using an OpenAI-compatible API or Ollama.

If you just want to run Wilma, the [`wilma-bootstrap`](https://github.com/dinaopt-wilma/wilma-bootstrap) repo sets up the whole stack.

## The Wilma stack

| Repo | Purpose |
|------|---------|
| [`wilma-bootstrap`](https://github.com/dinaopt-wilma/wilma-bootstrap) | Automated setup of the whole stack — start here |
| [`wilma-frontend`](https://github.com/dinaopt-wilma/wilma-frontend) | Web interface |
| [`wilma-backend`](https://github.com/dinaopt-wilma/wilma-backend) | API and data layer |
| [`wilma-ai-service`](https://github.com/dinaopt-wilma/wilma-ai-service) | Optional AI assistance (this repo) |
| [`wilma-lexservice`](https://github.com/dinaopt-wilma/wilma-lexservice) | Lexicon and definition lookup |

## Setup

This project requires Go version 1.24.2.

Run

```bash
go mod tidy
```

to install the required dependencies.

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
  -e PROVIDER_MODEL=gpt-5.6-terra \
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
PROVIDER_MODEL=gpt-5.6-terra
PROVIDER_API_KEY=sk-your-openai-api-key
RABBITMQ_URL=amqp://admin:admin@127.0.0.1:5672/
RABBITMQ_QUEUE=ai_prompts
```

## How to use

This service is meant to be used in conjunction with [RabbitMQ](https://www.rabbitmq.com/).
It consumes requests from the queue set in `RABBITMQ_QUEUE`.

The communication is structured as follows:

- **Request:** the message body is a JSON array of chat messages, each with a
  `role` and a `content`, e.g.
  `[{"role": "user", "content": "Explain double materiality."}]`.
  Set `reply_to` to the queue that should receive the answer and
  `correlation_id` to match the answer to the request.
- **Response:** the generated text is sent as plain text to the `reply_to`
  queue with the same `correlation_id`. If the request cannot be parsed or the
  provider fails, the response starts with `ERROR:`.

The message structure is defined in [service/structs.go](service/structs.go).

## Authors
Wilma was developed at the Westphalian University of Applied Sciences in the research project DiNaOpt4KMU by: 
- Agnes Widera
- Calvin Hünting
- Yannik Knist

## Licence

Copyright © 2024–2027, Westfälische Hochschule; Neidenburger Straße 43,
45897 Gelsenkirchen.

Licensed under the EUPL, Version 1.2 or – as soon as approved by the European
Commission – subsequent versions of the EUPL (the "Licence").

## Funding notice

<img src="docs/funding.png" alt="Kofinanziert von der Europäischen Union / Ministerium für Wirtschaft, Industrie, Klimaschutz und Energie des Landes Nordrhein-Westfalen" width="600">

This research project is supported and co-funded by the European Union and the
State of North Rhine-Westphalia through the "Regio.NRW – Transformation" funding
programme under the EFRE/JTF Programme NRW 2021–2027 (funding reference
EFRE-20600012).

Dieses Forschungsprojekt wird im Rahmen des Förderprogramms „Regio.NRW –
Transformation" des EFRE/JTF-Programms NRW 2021–2027 (Förderkennzeichen
EFRE-20600012) von der Europäischen Union und dem Land Nordrhein-Westfalen
unterstützt und kofinanziert.