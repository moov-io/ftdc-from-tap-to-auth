# Exercises

## Acquirer exercise

In this exercise you build an ISO 8583 authorization request in Go. You send the request to the issuer, and you read the response.

Files in `exercises/acquirer`:

- `main.go` - the exercise. It has `TODO` comments for the parts you must write.
- `templates.md` - code you can copy for each `TODO`.
- `main.tgo` - the **solution**. It is not compiled (the `.tgo` extension). Try the exercise first. To run the solution, copy it over `main.go`.

The spec for the messages is in [docs/iso8583-spec.md](../docs/iso8583-spec.md). A PDF copy is in [docs/iso8583-spec.pdf](../docs/iso8583-spec.pdf). The PDF still shows the expiry date as YYMM. The markdown and the code use MMYY.

### Steps

Run all commands from the repository root.

1. Start the issuer. Leave it running in a terminal:

   ```bash
   go run ./cmd/issuer
   ```

   The issuer listens for ISO 8583 messages on `localhost:8583` and for HTTP requests on `localhost:9090`.

1. In a second terminal, create an account. Copy the `id` from the response:

   ```bash
   curl --location 'http://127.0.0.1:9090/accounts' \
   --header 'Content-Type: application/json' \
   --data '{"Balance": 5000, "Currency": "USD", "Owner": "John Doe"}'
   ```

1. Issue a card for the account. Replace `{accountID}` with the account `id`. Copy the `pan` from the response:

   ```bash
   curl --location 'http://127.0.0.1:9090/accounts/{accountID}/cards' \
   --header 'Content-Type: application/json' \
   --data '{"expiry": "0935", "pin": "2233", "cvv": "1234"}'
   ```

   Each issuer creates its own card numbers. The PAN in your solution must be the `pan` of a card in your issuer.

1. Write the code for each `TODO` in `exercises/acquirer/main.go`. Put the `pan` from the previous step in the `PAN` field of the request.

1. Run the exercise:

   ```bash
   go run ./exercises/acquirer
   ```

### Expected result

- If the request has no PAN, or the PAN is not a card of your issuer, the issuer returns approval code `14` (invalid or unknown card).
- If the PAN is a card of your issuer and the account has enough balance, the issuer returns approval code `00` (approved).

To see the transaction in the issuer, list the transactions of the account:

```bash
curl --location 'http://127.0.0.1:9090/accounts/{accountID}/transactions'
```

### Use the workshop issuer (event only)

At the workshop you can send the message to the shared issuer. Change `issuerAddr` (`main.go`) or the address in `net.Dial` (`main.tgo`) to the address the presenter gives you. This address is not online after the event.
