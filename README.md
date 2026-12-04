# Fintech DevCon From Tap To Auth

A learning environment for exploring card [acquiring](https://moov.io/glossary/) and [issuing](https://moov.io/glossary/) systems built with Go.

## For Participants

Please, read instructions to be prepared for the workshop:

[Instructions](./setup.md)

To try the coding exercise, read the [exercises README](./exercises/README.md).

## Overview

FTDC Playground consists of:

1. Issuer: Manages accounts, cards, and transactions.
2. Acquirer: Manages merchants and processes payments.
3. Terminal: reads cards using NFC and sends payment requests to the Acquirer.
4. Card Personalizer: Writes Java Card Application (JCA) to NFC cards.
5. Receipt Printer: Prints receipts for transactions.
6. One More Thing: An event-only ISO 8583 server that prints the name of a participant. It is for the presenter.

See [Running the applications](#running-the-applications) for how to start each component.

Issuer and Acquirer communicate using the [ISO 8583](https://en.wikipedia.org/wiki/ISO_8583) standard, leveraging the following Go packages for efficient message handling and network management:

* [moov-io/iso8583](https://github.com/moov-io/iso8583) - A Golang library for packing and unpacking ISO 8583 messages, providing a seamless way to work with the standard message format.
* [moov-io/iso8583-connection](https://github.com/moov-io/iso8583-connection) - A Golang library that streamlines network management for ISO 8583, handling crucial tasks such as connection establishment, TLS configuration, heartbeat/echo/idle messaging, and request processing. Additionally, it features a connection pool with a re-connect capability to enhance reliability and performance.


## Out Of Scope

Please note that the following aspects are considered out of scope for this project:

1. **PCI and Security:** The project does not adhere to PCI compliance, and it handles sensitive data such as PANs, CVVs, and other card information in plain text. The card numbers the issuer generates use a Luhn check digit (see `issuer/models/luhn.go`), but the project does not validate card numbers with the Luhn algorithm. There are no fraud checks, encryption, or other security measures.
1. **Simplified Model:** This project uses a simplified model for the transaction process, which means some parts may be missing or not fully implemented.
1. **Performance Optimization:** The primary focus of this project is on simplicity, readability and clarity rather than performance. As such, the code has not been optimized for performance or resource efficiency.
1. **Testing Coverage:** The project does not include comprehensive test coverage as would be expected in a production application. It is recommended to enhance the testing suite if you plan to use this project as a foundation for a production system.

## Features

- Create and manage accounts and cards for the issuer
- Create and manage merchants for the acquirer
- Process payments using ISO 8583
- End-to-end testing with both components

### End-to-end Transaction Flow

Here is the end-to-end test to showcase the integration between the Issuer and Acquirer.

1. Initialize the Issuer and Acquirer applications.
2. Configure the Issuer and Acquirer API clients.
3. Create an account with a `$100` balance in the Issuer.
4. Issue a card for the created account.
5. Create a new merchant for the Acquirer.
6. Process a payment request for the merchant using the issued card.
7. Verify that the payment is authorized in the Acquirer.
8. Verify that an authorized transaction exists in the Issuer for the card.
9. Check the transaction details to ensure they match the payment information.
10. Check the merchant details of the transaction to ensure they match the merchant information.
11. Verify that the account's available balance and hold balance have been updated accordingly.

The test case outlined in [e2e_test.go](./e2e_test.go) and demonstrates an end-to-end transaction flow between the Issuer and Acquirer applications. 

Here are the sequence diagrams for each part of the flow:

#### Customer opens a bank account and gets a card

```mermaid
sequenceDiagram
    participant C as Customer
    participant I as Issuer

    C->>I: Open account ($100 balance)
    I-->>C: Account created
    C->>I: Request card for the account
    I-->>C: Card issued
```

#### Merchant registration with acquirer

```mermaid
sequenceDiagram
    participant M as Merchant
    participant A as Acquirer

    M->>A: Register with Acquirer
    A-->>M: Registration successful
```

#### Payment flow with Customer, Acquirer, and Issuer

```mermaid
sequenceDiagram
    participant C as Customer
    participant A as Acquirer
    participant I as Issuer

    %% Customer initiates payment using the issued card for a registered merchant
    %% Customer's request is an HTTP API call
    C->>A: HTTP API: Initiate payment using issued card (for registered merchant)

    %% Acquirer and Issuer use ISO 8583 messages with a socket TCP connection
    A->>I: ISO 8583 (TCP): Request transaction authorization
    I->>I: Find card by PAN (CVV and expiration are not checked)
    I->>I: Check cardholder (customer) balance
    I->>I: Update balance, put transaction amount on hold
    I-->>A: ISO 8583 (TCP): Transaction authorized

    %% Acquirer returns the result to the Customer
    A-->>C: HTTP API: Payment authorized
```

## Directory Structure

The directory structure for issuer and acquirer is outlined below:

### Issuer

- `/issuer`: Contains the source code for the Issuer app.
  - `app.go`: Sets up and manages the application's lifecycle.
  - `api.go`: Implements the RESTful API.
  - `config.go`: Handles the configuration settings.
  - `service.go`: Contains the business logic for the Issuer.
  - `repository.go`: Manages data access. The data is kept in memory and saved to `db/issuer_data.json` when the app stops.
  - `/client`:
    - `client.go`: Implements the API client functionality.
  - `/iso8583`:
    - `authorization.go`: Contains types for ISO 8583 authorization request and response.
    - `server.go`: Implements the Issuer server functionality for ISO 8583.
    - `spec.go`: Defines the ISO 8583 specification for the Issuer.
  - `/models`: Contains data models for the Issuer component.
    - `account.go`: Represents an account, available and hold balances.
    - `approval_code.go`: Represents an approval code.
    - `authorization.go`: Represents an authorization.
    - `card.go`: Represents a card.
    - `merchant.go`: Represents a merchant.
    - `transaction.go`: Represents a transaction and transaction status.

### Acquirer

- `/acquirer`: Contains the source code for the Acquirer application.
  - `app.go`: Sets up and manages the application's lifecycle.
  - `api.go`: Implements the RESTful API.
  - `config.go`: Handles the app configuration settings.
  - `service.go`: Contains the business logic for the Acquirer.
  - `repository.go`: Manages data access. The data is kept in memory and saved to `db/acquirer_data.json` when the app stops.
  - `/client`:
    - `client.go`: Implements the API client functionality.
  - `/iso8583`:
    - `authorization.go`: Contains types for ISO 8583 authorization request and response.
    - `client.go`: Implements the ISO 8583 client for communication with the Issuer server.
    - `spec.go`: Defines the ISO 8583 specification for the Acquirer component (the spec is the same as for the Issuer).
    - `stan_generator.go`: Generates unique System Trace Audit Numbers (STANs) for ISO 8583 messages.
  - `/models`:
    - `authorization_response.go`: Represents an authorization response.
    - `card.go`: Represents a card.
    - `merchant.go`: Represents a merchant.
    - `payment.go`: Represents a payment.

## Usage

### Prerequisites

- Install Go version 1.24 or later (see [go.dev/doc/install](https://go.dev/doc/install))
  - Debian/Ubuntu: `sudo apt install golang` (check that the version is 1.24 or later, or use the installer from go.dev)
  - MacOS: `brew install go`
- Install the PC/SC lite package and `pkg-config`. The terminal needs them to build.
  - Debian/Ubuntu: `sudo apt-get install pcscd libpcsclite-dev pkg-config`
  - MacOS: `brew install pcsc-lite`

Only if you have NFC card writer:

- Install Java Development Kit (JDK) 11
  - Debian/Ubuntu: `sudo apt install openjdk-11-jdk`
  - MacOS: `brew install openjdk@11`
- Install Ant
  - Debian/Ubuntu: `sudo apt install ant`
  - MacOS: `brew install ant`

### Running the applications

Run all commands from the repository root. The applications read their configuration (`configs/*.yaml`) and save their data (`db/`) with paths relative to the current directory.

1. Run `make build`. This builds only the issuer and the acquirer.
1. Start the issuer app with `./bin/issuer` (or `go run ./cmd/issuer`). Start the issuer first. The acquirer connects to the issuer when it starts, and it stops with `connection refused` if the issuer is not running.
1. In a second terminal, start the acquirer app with `./bin/acquirer` (or `go run ./cmd/acquirer`).

The issuer listens on `localhost:9090` (HTTP API) and `localhost:8583` (ISO 8583). The acquirer listens on `127.0.0.1:8080` (HTTP API).

To create an account, a card, a merchant and a payment, use the [curl requests](./docs/curl-requests.md) or the [Postman collections](#postman-collection).

#### Saved data

The issuer and the acquirer keep their data in memory. They save it to `db/issuer_data.json` and `db/acquirer_data.json` when they stop (for example with Ctrl+C). They load these files again when they start, so accounts, cards and payments stay after a restart. These files are not committed to git. To reset to an empty state, stop the applications and run:

```bash
rm db/*.json
```

#### Other components

These components are optional. Start each one in its own terminal from the repository root.

| Component | Command | Notes |
| --- | --- | --- |
| Receipt printer | `go run ./cmd/printer` | Listens on `0.0.0.0:8085`. Uses a mock printer if no thermal printer is connected. See [printer/README.md](./printer/README.md). |
| Terminal | `go run ./cmd/terminal` | Needs an NFC reader and a card. Uses `configs/terminal.yaml` (set `merchant_id` to a merchant you created). The printer URL is `http://127.0.0.1:8085`. See [terminal/README.md](./terminal/README.md). |
| Card personalizer | `make card-personalizer` | Needs an NFC card writer, JDK 11 and Ant. Listens on `0.0.0.0:7070`. On Linux, set `JAVA_HOME`, for example `make card-personalizer JAVA_HOME=/usr/lib/jvm/java-11-openjdk-amd64`. See [cardpersonalizer/README.md](./cardpersonalizer/README.md). |
| One More Thing | `go run ./cmd/onemorething` | Event only, for the presenter. Listens on `0.0.0.0:8588` and sends a receipt to the printer in `configs/one.yaml`. See [docs/onemorething.md](./docs/onemorething.md). |

The `presenter-*` targets in the `Makefile` start `ngrok` tunnels with the reserved workshop domains. They are for the presenter only, and they do not work without the workshop `ngrok` account.

### Running Tests

Run the end-to-end tests with `go test -v` (or run all tests with `make check`).

## API Reference

### Issuer API

- `POST /accounts`: Create a new account
- `GET /accounts/:id`: Get an account by ID
- `POST /accounts/:id/cards`: Issue a new card for the account
- `GET /accounts/:id/transactions`: Get transactions for an account

### Postman Collection

After running both issuing and acquiring servers as described above, you can make requests from the following Postman collection:
https://www.postman.com/lively-station-742249/cardflow-playground/overview

You can also import the files in the `docs` directory: `Acquirer.postman_collection.json`, `Issuer.postman_collection.json` and the environment `FTDC.postman_environment.json`. The environment uses the local addresses `http://127.0.0.1:8080` (acquirer) and `http://127.0.0.1:9090` (issuer). Set `accountID`, `merchantID`, `paymentID` and `cardNumber` in the environment from the API responses.

### Acquirer API

- `POST /merchants`: Create a new merchant
- `POST /merchants/:id/payments`: Create a new payment for a merchant
- `GET /merchants/:id/payments/:id`: Get a payment by ID for a merchant

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.
