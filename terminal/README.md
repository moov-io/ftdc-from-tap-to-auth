# Moov EMV

Moov's EMV package implements EMV kernel functionality for processing EMV
transactions. This package is a Go library that can be used to build EMV
compliant applications for processing credit and debit card transactions.

## Project Status

This project is currently in the early stages of development and is not ready
for production use.

## Dependencies

This project uses the following dependencies:

* PC/SC smart card reader (e.g. ACR122U)
* [pcsclite](https://pcsclite.apdu.fr/) - PC/SC middleware for Mac OS, Linux, Windows.

You can install pcsclite on Mac OS using `brew`:
```shell
brew install pcsc-lite
```

On Debian or Ubuntu, install pcsclite and `pkg-config`:
```shell
sudo apt-get install pcscd libpcsclite-dev pkg-config
```


## Usage

Clone the repository and then run the terminal from the repository root (the terminal reads `configs/terminal.yaml`):

```shell
$ go run ./cmd/terminal
```

The terminal sends payments to the acquirer in `acquirer_url` for the merchant in `merchant_id`. Start the issuer and the acquirer first, and create a merchant (see [curl requests](../docs/curl-requests.md)). Set `merchant_id` in `configs/terminal.yaml` to the ID of your merchant. The receipt printer in `printer_url` is optional (`go run ./cmd/printer`).

Please, tap a card to the reader when you see the message `Waiting for card...`.

## Security Warning

When you read the card data, be careful to not expose any sensitive information
when you share the output.
