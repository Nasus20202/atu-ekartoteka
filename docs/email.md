# Email

All transactional email is built and sent by the Go server
(`internal/platform/email`). Each message type has a Go builder
(`message_<type>.go`) and two templates in `templates/`: an HTML body and a
plain-text body. Both parts are placed in one shared layout
(`templates/layout.html.tmpl` and `templates/layout.txt.tmpl`) with the
application name and the privacy policy link. The HTML is styled by
`templates/email.css`, which is inlined into each element when the email is
rendered.

| Type                  | When it is sent                                           |
| --------------------- | --------------------------------------------------------- |
| `verification`        | a new tenant registers and must verify the email address  |
| `password_reset`      | a password reset is requested                             |
| `account_activation`  | an admin creates an account (temporary password included) |
| `account_approved`    | a pending account is approved by an admin                 |
| `admin_notification`  | a new user registers (sent to every admin)                |
| `vote_confirmation`   | a tenant asks for the voting confirmation link            |
| `voting_notification` | an admin notifies the eligible voters of a voting         |

Delivery needs `SMTP_HOST` (see [Configuration](configuration.md)). Without
it nothing is sent: each skipped email is logged with its message type
only, and in development (`APP_ENV=development`) the full text is logged
instead, which is how local flows stay testable. Sends are counted by the
`ekartoteka.email.sent` metric by type and outcome.

## Previewing messages

Render every message with sample data as HTML and text files:

```
make build
bin/e2etool email-preview --all <directory>
```

Single messages work too: `bin/e2etool email-preview <type> [json]` where
the argument names match the message builder's fields. Open the `.html`
files in a browser to check the layout; the `.txt` files show the plain-text
part. Values are escaped in the HTML part only.
