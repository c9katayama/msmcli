# msmcli

Microsoft 365 CLI focused on Microsoft Graph (SharePoint/OneDrive, Teams, Exchange/Outlook, OneNote, Excel, Microsoft Search, Intune).

## Quick start

1) Create an Entra ID app registration for a public client.
2) Grant delegated permissions you plan to use (e.g., `User.Read`, `Mail.ReadWrite`, `Calendars.ReadWrite`, `Sites.ReadWrite.All`, `ChannelMessage.Send`).
3) Login:

```bash
msm auth login --client-id <CLIENT_ID> --tenant <TENANT_ID> \
  --scope User.Read --scope Mail.ReadWrite --scope Calendars.ReadWrite \
  --scope Sites.ReadWrite.All --scope ChannelMessage.Send
```

4) Call Graph:

```bash
msm graph get /me
msm graph get /me/messages
```

## Notes

- Tokens are stored in `~/.config/msmcli/tokens.json`.
- Config is stored in `~/.config/msmcli/config.json`.
- Beta-only/preview areas are not official targets, except Intune which is treated as supported (admin scopes required).
