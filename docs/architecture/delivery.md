# Delivery

The forwarder sends every message through Proton's SMTP submission, from the account's own address to the account itself. The original sender goes into Reply-To. It then deletes the copy that Proton keeps under Sent for good.

## Rationale and alternatives

- Through SMTP submission, a message arrives like any other. Reply-To, the Message-Id the forwarder sets and long lines come through unchanged.
- An import through Proton's API puts the message into the inbox without a push notification.
- Sending through the API loses Reply-To. Proton ignores the one in a draft, so replies would go to the account itself. The same happens with Proton Mail Bridge.
- If the copy under Sent only went to the trash, Proton Mail would show a note in the conversation that it contains deleted messages.

## Drawbacks

- SMTP submission needs a paid plan with a custom domain, and deleting the copy needs a login next to the SMTP token.
- Proton's SMTP server accepts headers with non-ASCII addresses, but doesn't announce SMTPUTF8. Nothing guarantees that this keeps working.
