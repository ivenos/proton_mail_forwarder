# Without Docker

Build the forwarder with Go, sign in once and start it:

```sh
git clone https://github.com/ivenos/proton_mail_forwarder.git
cd proton_mail_forwarder
go build -o proton_mail_forwarder ./src
./proton_mail_forwarder login
export PROTON_SMTP_USERNAME=hello@example.com
export PROTON_SMTP_TOKEN=your-smtp-token
./proton_mail_forwarder serve
```

It listens on `127.0.0.1:2525` and keeps the session in `~/.config/proton_mail_forwarder`, on Windows in `%AppData%\proton_mail_forwarder`. `SMTP_LISTEN` and `DATA_DIR` change that. The README lists [all environment variables](../README.md#environment-variables).
