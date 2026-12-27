# Architecture

The forwarder is a small SMTP server in one Go program. It puts the account's address into From, next to the original sender's name, and hands the message to Proton's SMTP server, addressed to the account itself. With the stored login it then finds the copy under Sent through Proton's API and deletes it.

## Goals

- Mail from your own apps, such as contact forms and notifications, lands in your Proton Mail inbox like any other message.
- Once signed in, the forwarder runs on its own.

## Non-goals

- Sending mail to other people.
- Access to the mailbox for mail apps, as Proton Mail Bridge offers it.
- Receiving mail from the internet.

## Decisions

To reopen a decision, describe a concrete case where it causes a problem. Preferring another solution isn't enough.

- [Mail goes out through Proton's SMTP submission, without Proton Mail Bridge running in between. No import through the API and no direct delivery to Proton's MX.](delivery.md)
- Mail is sent from the account's own address. The original sender goes into Reply-To.
- Updates come as new images. The program doesn't update itself, and releases have no prebuilt programs. Without Docker, build from source.
- The key password is never stored in `session.json`.
- The container runs as root, so a data folder that Docker creates on the host stays writable.
- [The copy under Sent is deleted for good, not moved to the trash.](delivery.md)
- CI also runs the tests on Windows, because the forwarder can be built from source there.
- A 554 reply changes no status. After a failed send, the healthcheck stays failed until the next hourly check.
