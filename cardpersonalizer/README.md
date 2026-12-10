# Card personalizer

The card personalizer writes a Java Card application to an NFC card. You need an NFC card writer for it. If you have no card writer, you do not need this component. Issue cards without `?flashCard=true` instead (see [curl requests](../docs/curl-requests.md)).

## How to Run

Run the commands from the repository root.

First install JDK 11 and Ant (see the [README](../README.md#prerequisites)). Set `JAVA_HOME` to the JDK 11 directory:

- macOS (Homebrew): `/opt/homebrew/opt/openjdk@11`
- Debian/Ubuntu: `/usr/lib/jvm/java-11-openjdk-amd64`

Then start the card personalizer. It listens on port `7070`:

```
JAVA_HOME=/usr/lib/jvm/java-11-openjdk-amd64 go run ./cmd/cardpersonalizer
```

You can also use `make`. The default `JAVA_HOME` in the `Makefile` is the macOS Homebrew path, so set your own path on Linux:

```
make card-personalizer JAVA_HOME=/usr/lib/jvm/java-11-openjdk-amd64
```

The default reader name is `ACR1252 Dual Reader PICC` (see `cardpersonalizer/config.go`).

To write a card, issue it with `?flashCard=true` (see [curl requests](../docs/curl-requests.md)). The issuer uses `card_personalizer_url` in `configs/issuer.yaml`. The default is `http://localhost:7070`.

## Workshop tunnel (presenter only)

At the workshop, the presenter makes the card personalizer available on the internet with `ngrok`. Participants do not need this step.

```
ngrok http --url=<your-ngrok-domain> 7070
```

You need an AUTH token from your own ngrok account to run the tunnel. The domain `ftdc-card-maker.ngrok.io` is reserved for the workshop and is not available to other accounts. `make presenter-card-personalizer` uses this domain.
