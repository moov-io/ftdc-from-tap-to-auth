# Instructions for Participants

## Prerequisites

### Development Environment
- **Install Go**: Download and install Go from [golang.org](https://go.dev/doc/install)
- **Install PCSC Lite** (and `pkg-config` on Linux). The terminal needs them to build.
  - macOS: `brew install pcsc-lite`
  - Debian/Ubuntu: `sudo apt-get install pcscd libpcsclite-dev pkg-config`

### Repository Setup
1. Clone the repository:
   ```bash
   git clone https://github.com/moov-io/ftdc-from-tap-to-auth.git
   cd ftdc-from-tap-to-auth
   ```

2. Install Go modules
   ```bash
   go mod download
   ```

3. Verify your setup:
   ```bash
   make check
   ```

   There should be no errors. If you encounter issues, please let us know via FTDC App.

   Run all commands in this document from the repository root.

### Postman Installation
1. Download and install [Postman Desktop App](https://www.postman.com/downloads/) - the online version does not support localhost requests, so you must use the desktop app.

2. Import the provided collections using one of these methods:

   **Option A: Local Files**
   - Import `docs/Acquirer.postman_collection.json`
   - Import `docs/Issuer.postman_collection.json`

   **Option B: Get Collection Online**
   - Import Collection from the shared workspace: [CardFlow Playground](https://www.postman.com/lively-station-742249/cardflow-playground/overview)

   Also import the environment `docs/FTDC.postman_environment.json` and select it in Postman. It sets `acquirerBaseURL` (`http://127.0.0.1:8080`) and `issuerBaseURL` (`http://127.0.0.1:9090`). Set `accountID`, `merchantID`, `paymentID` and `cardNumber` from the API responses.

   If you do not use Postman, use the [curl requests](docs/curl-requests.md).


### Developer Environment

If you plan to do coding exercises (see [exercises/README.md](exercises/README.md)), we highly recommend setting up a local development environment with Go and Go LSP configured. If you are using VSCode, you may only need Go plugin installed (assuming you have Go installed already).

If you are using another editor, please refer to the Go documentation for setting up your environment.

## Next Steps

This is optional. Only if you're curious and have time.

Once you've completed the setup, run these commands from the repository root. Start the `issuer` first:
```
go run ./cmd/issuer
```
then, in a second terminal, run `acquirer`:

```bash
go run ./cmd/acquirer
```

And try out the Postman collections or the [curl requests](docs/curl-requests.md).

The applications save their data in `db/*.json` when they stop. To start with empty data, stop the applications and run `rm db/*.json`.

The instructions work on macOS and Linux.
