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

## How to use

This service is meant to be used in conjunction with [RabbitMQ](https://www.rabbitmq.com/).

The communication should be structured as follows:
