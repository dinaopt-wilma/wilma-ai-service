# Third-Party Notices

The Wilma AIService depends on third-party components. This file lists those
components and their licenses. The licenses below apply to the third-party
components only, not to Wilma itself (see LICENSE).

Each module ships its own license file, retrieved during build; those files
contain the authoritative copyright notices.

## Dependencies

| Module | License |
| --- | --- |
| `github.com/joho/godotenv` | MIT |
| `github.com/rabbitmq/amqp091-go` | BSD-2-Clause (dual-licensed with MPL-2.0) |

`amqp091-go` is dual-licensed; this project relies on it under BSD-2-Clause.

## External services

Not bundled; provided by the operator at runtime.

| Service | License / terms |
| --- | --- |
| RabbitMQ | MPL-2.0 |
| <!-- TODO: LLM provider --> | Operator-provided credentials required; usage may incur cost |

## Corrections

If a component is listed incorrectly or is missing, please open an issue.
