# Collection of Curl Requests

The following collection can be used if you don't have Postman installed or prefer to use curl commands directly.

Before you start:

1. Run all commands from the repository root.
1. Start the issuer first, then start the acquirer (see [Running the applications](../README.md#running-the-applications)).
1. Replace `{accountID}`, `{merchantID}`, `{paymentID}` and `{cardNumber}` with the values from the previous responses.

The default ports are `9090` for the issuer API and `8080` for the acquirer API.

## Issuer

### Create Account

```bash
curl --location 'http://127.0.0.1:9090/accounts' \
--header 'Content-Type: application/json' \
--data '{
    "Balance": 5000,
    "Currency": "USD",
    "Owner": "John Doe"
}'
```

The response has the account `id`. Use it as `{accountID}` in the next requests.

### Get Account

```bash
curl --location 'http://127.0.0.1:9090/accounts/{accountID}'
```

### Issue Card

```bash
curl --location 'http://127.0.0.1:9090/accounts/{accountID}/cards' \
--header 'Content-Type: application/json' \
--data '{
    "expiry": "0935",
    "pin": "2233",
    "cvv": "1234"
}'
```

The response has the card `pan`, `expiry` and `cvv`. Use the `pan` as `{cardNumber}` in the payment request.

- `expiry` uses the `MMYY` format. For example, `0935` is September 2035.
- The request body is optional. The card keeps the `expiry` and `cvv` from the body. If you do not send a body, the card has an empty `expiry` and `cvv`.
- If the account does not exist, the response is `404`.

#### Write the card to an NFC card (`flashCard`)

Add `?flashCard=true` to the URL only if you have an NFC card writer, and the card personalizer is running.

```bash
curl --location 'http://127.0.0.1:9090/accounts/{accountID}/cards?flashCard=true' \
--header 'Content-Type: application/json' \
--data '{
    "expiry": "0935",
    "pin": "2233",
    "cvv": "1234"
}'
```

With `flashCard=true`, the issuer sends the card to the card personalizer. The body must include a valid `expiry` (`MMYY`) and a 4-digit `pin`. The issuer uses the `card_personalizer_url` from `configs/issuer.yaml`. The default is `http://localhost:7070`. The workshop URL (`https://ftdc-card-maker.ngrok.io`) is for the event only.

### List Transactions

```bash
curl --location 'http://127.0.0.1:9090/accounts/{accountID}/transactions'
```

## Acquirer

### Register Merchant

```bash
curl --location 'http://127.0.0.1:8080/merchants' \
--header 'Content-Type: application/json' \
--data '{
    "Name": "Demo Merchant",
    "MCC": "1234",
    "PostalCode": "123-4567",
    "WebSite": "http://cardflow-demo.com"
}'
```

The response has the merchant `ID`. Use it as `{merchantID}` in the next requests.

### Create Payment

Use the `pan`, `expiry` and `cvv` of the card you issued.

```bash
curl --location 'http://127.0.0.1:8080/merchants/{merchantID}/payments' \
--header 'Content-Type: application/json' \
--data '{
    "Amount": 100,
    "Currency": "USD",
    "Card": {
        "Number": "{cardNumber}",
        "ExpirationDate": "0935",
        "CardVerificationValue": "1234"
    }
}'
```

The response has the payment `ID` and the `Status`. Use the `ID` as `{paymentID}` in the next request. The status is `authorized` when the issuer approves the payment. It is `declined` when the card is unknown or the balance is too low.

### Get Payment

```bash
curl --location 'http://127.0.0.1:8080/merchants/{merchantID}/payments/{paymentID}'
```

### List Merchant Payments

```bash
curl --location 'http://127.0.0.1:8080/merchants/{merchantID}/payments'
```
