<div align="center">

<picture>
  <source media="(prefers-color-scheme: dark)" srcset=".github/assets/proton_mail_forwarder-logo-on-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset=".github/assets/proton_mail_forwarder-logo-on-light.svg">
  <img alt="Proton Mail Forwarder" src=".github/assets/proton_mail_forwarder-logo-auto.svg" width="50%">
</picture>

<a href="https://hub.docker.com/r/ivenos/proton_mail_forwarder"><picture><source media="(prefers-color-scheme: dark)" srcset="https://shieldcn.dev/docker/pulls/ivenos/proton_mail_forwarder.svg?variant=outline&amp;size=sm&amp;mode=dark&amp;logo=docker&amp;logoColor=2496ED"><img alt="Docker Pulls" src="https://shieldcn.dev/docker/pulls/ivenos/proton_mail_forwarder.svg?variant=outline&amp;size=sm&amp;mode=light&amp;logo=docker&amp;logoColor=2496ED"></picture></a>
<a href="https://github.com/sponsors/ivenos"><picture><source media="(prefers-color-scheme: dark)" srcset="https://shieldcn.dev/badge/Sponsor.svg?variant=outline&amp;size=sm&amp;mode=dark&amp;logo=githubsponsors&amp;logoColor=DB61A2"><img alt="Sponsor" src="https://shieldcn.dev/badge/Sponsor.svg?variant=outline&amp;size=sm&amp;mode=light&amp;logo=githubsponsors&amp;logoColor=BF3989"></picture></a>

Proton Mail Forwarder is a small mail server that forwards mail from your apps into your Proton Mail inbox like any other message, without Proton Mail Bridge and without a copy under Sent.

</div>

---

## Installation

Requires Docker 23 or newer, a paid Proton Mail plan with a custom domain, and an [SMTP token](https://proton.me/support/smtp-submission) for an address on it.

```yaml
services:
  forwarder:
    image: ivenos/proton_mail_forwarder:latest
    environment:
      PROTON_SMTP_USERNAME: hello@example.com
      PROTON_SMTP_TOKEN: your-smtp-token
    volumes:
      - ./data:/data
    restart: unless-stopped
```

```sh
docker compose up -d
docker compose exec forwarder proton_mail_forwarder login
```

### Signing in

- The login is needed to delete the copies under Sent, the SMTP token only sends.
- Two-factor login works with an authenticator app, not with a security key alone.
- `session.json` in the data folder can see subjects and addresses and delete mail, but not read messages. Keep it private.
- `proton_mail_forwarder logout` ends the session.

## Usage

Apps send to port 25 of the container, without TLS. Keep the port inside a Docker network.

- Messages show the original sender's name, replies go to the sender.
- Every message lands in your own inbox, under the recipient's address if it is one of yours.
- The copy under Sent is deleted for good. Failed deletions are retried hourly for a day.
- Mail that cannot be delivered right now gets a temporary error (451), mail Proton refuses a permanent one (554).
- `proton_mail_forwarder healthcheck` fails while mail cannot be delivered, a copy stays under Sent or the forwarder hangs.

## Environment variables

| Variable | Default | Description |
|---|---|---|
| `SMTP_LISTEN` | `:25` | Address and port to listen on |
| `SMTP_USERNAME` | - | Username the apps log in with, optional |
| `SMTP_PASSWORD` | - | Password for `SMTP_USERNAME` |
| `PROTON_SMTP_USERNAME` | - | Address of the SMTP token (required) |
| `PROTON_SMTP_TOKEN` | - | SMTP token (required) |
| `MAX_MESSAGE_SIZE` | `26214400` | Largest message in bytes, up to 36480000 |
| `DATA_DIR` | `/data` | Folder for the session and the state |

## Documentation

- [Without Docker](docs/without-docker.md): build the forwarder from source and run it directly
- [Architecture](docs/architecture/README.md): how Proton Mail Forwarder works, its goals and its decisions
- [Contributing](CONTRIBUTING.md): how to contribute and how the project is maintained

## License

Copyright © Iven Schlösser. Proton Mail Forwarder is free software, licensed under the [GNU General Public License v3.0 only](LICENSE). You may use, modify and redistribute it. Anyone distributing a modified version must release it under the same license and make its source code available.

The Proton Mail Forwarder logo is not covered by this license. You may pass it on with unmodified copies of Proton Mail Forwarder. If you release a modified version, give it its own logo.

Proton Mail Forwarder builds on [go-proton-api](https://github.com/ProtonMail/go-proton-api) and [gopenpgp](https://github.com/ProtonMail/gopenpgp) by Proton AG and on [go-smtp](https://github.com/emersion/go-smtp), each under the MIT License.

Proton Mail Forwarder is not affiliated with or endorsed by Proton AG. "Proton" and "Proton Mail" are trademarks of Proton AG.
