# Mailer

## Overview
Sends emails through an SMTP server or the local `sendmail` command.

## Interface
- `Mailer` (`mailer.go`): `Send(message *Message) error`.
- `Message`: `From`, `To`, `Cc`, `Bcc`, `Subject`, `HTML`, `Text`, `Headers`, `Attachments`, `InlineAttachments`.
- `SMTPClient` (`smtp.go`): `Host`, `Port`, `Username`, `Password`, `TLS`, `AuthMethod`, `LocalName`. `SMTPAuthPlain` and `SMTPAuthLogin` are the auth methods.
- `Sendmail` (`sendmail.go`): no configuration.
- `SendInterceptor` with `OnSend()` and `SendEvent`: both clients let hooks change or stop a message.

## Invariants
- A message is sent only if every `OnSend` handler calls `e.Next()`. The message sent is `e.Message`, so a handler can replace it.
- SMTP uses authentication only if there is a username or a password. Any `AuthMethod` other than `LOGIN` means `PLAIN`.
- `LOGIN` sends the credentials only over TLS or to localhost.
- SMTP creates the plain text version from the HTML when `Text` is empty (`html2Text`).
- SMTP adds a `Message-ID` with the domain of the sender, unless the headers already have one. Custom headers are added and do not replace the standard ones.
- `Sendmail` always sends `text/html` and ignores `Headers`, `Attachments` and `InlineAttachments`.
- Neither client checks that the sender or the recipients are set.
- The attachment readers are consumed, so a message with attachments cannot be sent twice without resetting them.

## Side Effects
- `SMTPClient.Send` opens a network connection for each message and waits for the result. This package sets no timeout.
- `Sendmail.Send` runs `sendmail -i -t` and waits for it. It looks in `/usr/sbin`, `/usr/bin` and then the `PATH`.

## Verification
- Run: `go test ./tools/mailer/...`
