# Decisions

Reopen one of these with a case it gets wrong, not with a preference.

| ID | Decision | Date | Source |
|---|---|---|---|
| ADR-0001 | Mail goes out through Proton's SMTP submission, without Proton Mail Bridge running in between. No import through the API and no direct delivery to Proton's MX. | 2026-11-29 | |
| ADR-0002 | Mail is sent from the account's own address. The original sender goes into Reply-To. | 2026-11-29 | |
| ADR-0003 | Updates come as new images. The program doesn't update itself, and releases have no prebuilt programs. Without Docker, build from source. | 2026-11-29 | |
| ADR-0004 | The key password is never stored in `session.json`. | 2026-11-29 | |
| ADR-0005 | The container runs as root, so a data folder that Docker creates on the host stays writable. | 2026-11-29 | |
| ADR-0006 | The copy under Sent is deleted for good, not moved to the trash. | 2026-11-29 | |
| ADR-0007 | A 554 reply changes no status. After a failed send, the healthcheck stays failed until the next hourly check. | 2026-11-29 | |
