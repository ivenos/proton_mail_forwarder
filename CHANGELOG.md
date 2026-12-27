# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Fixed

- A message is no longer forwarded cut off when an app that sends it in chunks loses the connection.
- The subject and the format of a message are kept when its From, Reply-To or another replaced field is empty.
- A sender's name keeps the space after a dot, as in Dr. Smith.
- Mail from cron shows its name, Cron Daemon, instead of its address.
- A message to one of your addresses with a +tag, such as hello+shop@example.com, lands under that address.
- A message without headers whose first line has a colon, such as "ERROR: disk full", no longer arrives empty.
- A line that starts with a dot no longer gets a second one when the app ends its lines without a carriage return.
- Apps that keep their connections open no longer lock out other apps.
- Large messages over a slow connection no longer fail and arrive several times.
- Stopping the forwarder or sending a large message while it renews the session no longer signs it out.
- Starting on a full disk or a power cut right after a start no longer signs the forwarder out. On a full disk it now stops with an error.
- A lost connection to Proton no longer blocks the next messages for several minutes.
- The copy of an unconfirmed message under Sent is also deleted when Proton could not be reached for a while or the forwarder was restarted.
- An app version that Proton no longer accepts is reported as such, not as a missing login.
- The healthcheck no longer fails for up to an hour after the computer slept or its clock was corrected.
- The healthcheck no longer fails for a day when Proton deleted a copy under Sent but answered with an error, or when the forwarder was killed at that moment.

## [1.2.0] - 2026-12-21

### Changed

- **Breaking:** Pulling the Docker image needs Docker 23 or newer. Its download is smaller.
- proton-bridge 3.27.2 -> 3.27.3

## [1.1.4] - 2026-12-19

### Changed

- golang.org/x/net v0.63.0 -> v0.65.0 ([#15], [#17])
- golang.org/x/term v0.48.0 -> v0.49.0 ([#16])
- alpine 3.25.0 -> 3.25.1 ([#18])

## [1.1.3] - 2026-12-11

### Changed

- golang.org/x/sys v0.50.0 -> v0.51.0 ([#13])
- go 1.27.4 -> 1.27.5 ([#14])

## [1.1.2] - 2026-12-07

### Changed

- golang.org/x/net v0.62.0 -> v0.63.0 ([#8])
- github.com/quic-go/quic-go v0.59.0 -> v0.59.1 ([#9])
- alpine 3.24.4 -> 3.25.0 ([#12])

### Added

- Images list their packages and carry a signed record of their build.

## [1.1.1] - 2026-11-17

### Changed

- golang.org/x/term v0.47.0 -> v0.48.0 ([#6])
- github.com/emersion/go-smtp v0.25.1 -> v0.26.0 ([#7])
- proton-bridge 3.27.1 -> 3.27.2

## [1.1.0] - 2026-11-12

### Changed

- github.com/emersion/go-smtp v0.25.0 -> v0.25.1 ([#3])
- golang.org/x/sys v0.49.0 -> v0.50.0 ([#4])
- alpine 3.24.3 -> 3.24.4 ([#5])
- go 1.27.3 -> 1.27.4 ([#5])

### Fixed

- Mail no longer goes to an address that cannot receive mail, such as an external one.
- Replies reach the sender even when the sender's name uses an unknown character set.
- A message without headers, such as the output of a script, arrives with its text.
- An app that stops sending in the middle of a message gets a temporary error instead of a permanent one.
- A large message over a slow connection no longer times out while it is still arriving.
- A missing data folder no longer ends the session at Proton.
- The healthcheck no longer passes while a renewed session could not be saved.
- After a restart, a message Proton Mail did not confirm no longer keeps the healthcheck failing for a day.
- Pressing Ctrl-C at the password prompt no longer leaves the terminal without echo.
- `logout` no longer blames Proton when the data folder cannot be used.

### Added

- Apps can send from addresses with umlauts or other characters outside ASCII.

## [1.0.0] - 2026-10-31

### Added

- An SMTP server that hands every message to Proton Mail for the inbox, with a notification, and removes the copy in Sent.
- `login` signs in once, with two-factor code and CAPTCHA if Proton asks for them.
- `logout` ends the session and deletes it.
- An optional username and password for the apps that send.
- A healthcheck that fails while mail cannot be delivered, a copy stays under Sent or the forwarder hangs.
- Each new Proton Mail Bridge release is followed on its own.
- An image for amd64 and arm64 on Docker Hub.

[Unreleased]: https://github.com/ivenos/proton_mail_forwarder/compare/v1.2.0...HEAD
[1.2.0]: https://github.com/ivenos/proton_mail_forwarder/compare/v1.1.4...v1.2.0
[1.1.4]: https://github.com/ivenos/proton_mail_forwarder/compare/v1.1.3...v1.1.4
[1.1.3]: https://github.com/ivenos/proton_mail_forwarder/compare/v1.1.2...v1.1.3
[1.1.2]: https://github.com/ivenos/proton_mail_forwarder/compare/v1.1.1...v1.1.2
[1.1.1]: https://github.com/ivenos/proton_mail_forwarder/compare/v1.1.0...v1.1.1
[1.1.0]: https://github.com/ivenos/proton_mail_forwarder/compare/v1.0.0...v1.1.0
[1.0.0]: https://github.com/ivenos/proton_mail_forwarder/releases/tag/v1.0.0
[#18]: https://github.com/ivenos/proton_mail_forwarder/issues/18
[#17]: https://github.com/ivenos/proton_mail_forwarder/issues/17
[#16]: https://github.com/ivenos/proton_mail_forwarder/issues/16
[#15]: https://github.com/ivenos/proton_mail_forwarder/issues/15
[#14]: https://github.com/ivenos/proton_mail_forwarder/issues/14
[#13]: https://github.com/ivenos/proton_mail_forwarder/issues/13
[#12]: https://github.com/ivenos/proton_mail_forwarder/issues/12
[#9]: https://github.com/ivenos/proton_mail_forwarder/issues/9
[#8]: https://github.com/ivenos/proton_mail_forwarder/issues/8
[#7]: https://github.com/ivenos/proton_mail_forwarder/issues/7
[#6]: https://github.com/ivenos/proton_mail_forwarder/issues/6
[#5]: https://github.com/ivenos/proton_mail_forwarder/issues/5
[#4]: https://github.com/ivenos/proton_mail_forwarder/issues/4
[#3]: https://github.com/ivenos/proton_mail_forwarder/issues/3
