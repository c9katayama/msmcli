# msmcli Command Design (Complete)

Date: 2026-02-23

## Goals

- Provide a Microsoft Graph-first CLI for daily Microsoft 365 operations.
- Offer service-specific commands for the official support scope, with predictable flags and output.
- Keep a raw Graph passthrough for anything outside the curated commands.

## Non-Goals

- Replace the Microsoft Graph API surface with one-to-one CLI commands for every endpoint.
- Support beta-only APIs unless explicitly marked as beta.

## Global Flags

| Flag | Description | Default |
| --- | --- | --- |
| `--profile` | Profile name | `default` |
| `--output` | Output format (`json` or `plain`) | `json` |
| `--beta` | Use Graph `beta` endpoint | `false` |
| `--api-base` | Override Graph base URL | empty |

## Command Groups

### auth

| Command | Description |
| --- | --- |
| `msm auth login --tenant --client-id [--scope ...] [--profile]` | Device code login and save profile |
| `msm auth status` | Show profile and token status |
| `msm auth profiles` | List configured profiles |
| `msm auth logout [--profile]` | Delete cached tokens |

### graph (raw)

| Command | Description |
| --- | --- |
| `msm graph get <path>` | Raw GET |
| `msm graph post <path> --body` | Raw POST |
| `msm graph patch <path> --body` | Raw PATCH |
| `msm graph delete <path>` | Raw DELETE |
| `msm graph request <method> <path> [--body] [--content-type]` | Raw request |

### onedrive (files and folders)

| Command | Graph Endpoint (v1.0 unless noted) | Description |
| --- | --- | --- |
| `msm onedrive drives list` | `GET /me/drives` | List drives for signed-in user |
| `msm onedrive drive get --drive-id` | `GET /drives/{drive-id}` | Get drive |
| `msm onedrive item get --drive-id --item-id` | `GET /drives/{drive-id}/items/{item-id}` | Get drive item |
| `msm onedrive item list --drive-id --item-id` | `GET /drives/{drive-id}/items/{item-id}/children` | List children |
| `msm onedrive item list-root --drive-id` | `GET /drives/{drive-id}/root/children` | List root children |
| `msm onedrive item upload --drive-id --parent-id --name --file` | `PUT /drives/{drive-id}/items/{parent-id}:/{filename}:/content` | Upload/replace small file (<=250MB) |
| `msm onedrive item upload-large --drive-id --parent-id --name --file` | `POST /drives/{drive-id}/items/{parent-id}:/{filename}:/createUploadSession` | Upload large file via session |
| `msm onedrive item download --drive-id --item-id --out` | `GET /drives/{drive-id}/items/{item-id}/content` | Download file |
| `msm onedrive item delete --drive-id --item-id` | `DELETE /drives/{drive-id}/items/{item-id}` | Delete item |
| `msm onedrive item mkdir --drive-id --parent-id --name` | `POST /drives/{drive-id}/items/{parent-id}/children` | Create folder |
| `msm onedrive item share-link --drive-id --item-id --type --scope` | `POST /drives/{drive-id}/items/{item-id}/createLink` | Create sharing link |
| `msm onedrive item invite --drive-id --item-id --recipients --roles` | `POST /drives/{drive-id}/items/{item-id}/invite` | Invite users to item |

### sharepoint (sites, lists, libraries)

| Command | Graph Endpoint | Description |
| --- | --- | --- |
| `msm sharepoint site get --site-id` | `GET /sites/{site-id}` | Get site |
| `msm sharepoint site get-by-path --hostname --path` | `GET /sites/{hostname}:/{path}` | Get site by path |
| `msm sharepoint site list-subsites --site-id` | `GET /sites/{site-id}/sites` | List subsites |
| `msm sharepoint list list --site-id` | `GET /sites/{site-id}/lists` | List lists |
| `msm sharepoint list get --site-id --list-id` | `GET /sites/{site-id}/lists/{list-id}` | Get list |
| `msm sharepoint list item list --site-id --list-id` | `GET /sites/{site-id}/lists/{list-id}/items` | List list items |
| `msm sharepoint list item get --site-id --list-id --item-id` | `GET /sites/{site-id}/lists/{list-id}/items/{item-id}` | Get list item |
| `msm sharepoint list item create --site-id --list-id --fields` | `POST /sites/{site-id}/lists/{list-id}/items` | Create list item |
| `msm sharepoint list item update --site-id --list-id --item-id --fields` | `PATCH /sites/{site-id}/lists/{list-id}/items/{item-id}/fields` | Update list item fields |
| `msm sharepoint drive list --site-id` | `GET /sites/{site-id}/drives` | List document libraries |
| `msm sharepoint drive get-default --site-id` | `GET /sites/{site-id}/drive` | Get default document library |

### teams

| Command | Graph Endpoint | Description |
| --- | --- | --- |
| `msm teams joined list` | `GET /me/joinedTeams` | List teams joined by the user |
| `msm teams team get --team-id` | `GET /teams/{team-id}` | Get team |
| `msm teams channel list --team-id` | `GET /teams/{team-id}/channels` | List channels |
| `msm teams channel get --team-id --channel-id` | `GET /teams/{team-id}/channels/{channel-id}` | Get channel |
| `msm teams channel create --team-id --body` | `POST /teams/{team-id}/channels` | Create channel |
| `msm teams message list --team-id --channel-id` | `GET /teams/{team-id}/channels/{channel-id}/messages` | List channel root messages |
| `msm teams message list-replies --team-id --channel-id --message-id` | `GET /teams/{team-id}/channels/{channel-id}/messages/{message-id}/replies` | List message replies |
| `msm teams message send --team-id --channel-id --body` | `POST /teams/{team-id}/channels/{channel-id}/messages` | Send channel message |
| `msm teams chat message list --chat-id` | `GET /chats/{chat-id}/messages` | List chat messages |
| `msm teams chat message send --chat-id --body` | `POST /chats/{chat-id}/messages` | Send chat message |
| `msm teams channel files-folder --team-id --channel-id` | `GET /teams/{team-id}/channels/{channel-id}/filesFolder` | Get channel files folder |

### outlook (mail, calendar, contacts)

| Command | Graph Endpoint | Description |
| --- | --- | --- |
| `msm outlook mail list` | `GET /me/messages` | List messages |
| `msm outlook mail get --message-id` | `GET /me/messages/{id}` | Get message |
| `msm outlook mail send --body` | `POST /me/sendMail` | Send mail |
| `msm outlook mail create-draft --body` | `POST /me/messages` | Create draft |
| `msm outlook mail delete --message-id` | `DELETE /me/messages/{id}` | Delete message |
| `msm outlook mail move --message-id --folder-id` | `POST /me/messages/{id}/move` | Move message |
| `msm outlook calendar list` | `GET /me/events` | List events |
| `msm outlook calendar view --start --end` | `GET /me/calendar/calendarView?startDateTime=...&endDateTime=...` | Calendar view |
| `msm outlook calendar get --event-id` | `GET /me/events/{id}` | Get event |
| `msm outlook calendar create --body` | `POST /me/events` | Create event |
| `msm outlook calendar update --event-id --body` | `PATCH /me/events/{id}` | Update event |
| `msm outlook contacts list` | `GET /me/contacts` | List contacts |
| `msm outlook contacts get --contact-id` | `GET /me/contacts/{id}` | Get contact |
| `msm outlook contacts create --body` | `POST /me/contacts` | Create contact |
| `msm outlook contacts update --contact-id --body` | `PATCH /me/contacts/{id}` | Update contact |

### onenote

| Command | Graph Endpoint | Description |
| --- | --- | --- |
| `msm onenote notebook list` | `GET /me/onenote/notebooks` | List notebooks |
| `msm onenote section list --notebook-id` | `GET /me/onenote/notebooks/{id}/sections` | List sections |
| `msm onenote page list --section-id` | `GET /me/onenote/sections/{id}/pages` | List pages |
| `msm onenote page create --section-id --file` | `POST /me/onenote/sections/{id}/pages` | Create page (HTML body) |
| `msm onenote page get-content --page-id` | `GET /me/onenote/pages/{id}/content` | Get page content |
| `msm onenote page update --page-id --file` | `PATCH /me/onenote/pages/{id}/content` | Update page content |

### excel

| Command | Graph Endpoint | Description |
| --- | --- | --- |
| `msm excel workbook worksheets list --drive-id --item-id` | `GET /drives/{drive-id}/items/{item-id}/workbook/worksheets` | List worksheets |
| `msm excel workbook worksheet get --drive-id --item-id --sheet` | `GET /drives/{drive-id}/items/{item-id}/workbook/worksheets/{id|name}` | Get worksheet |
| `msm excel workbook worksheet add --drive-id --item-id --name` | `POST /drives/{drive-id}/items/{item-id}/workbook/worksheets` | Add worksheet |
| `msm excel workbook range get --drive-id --item-id --sheet --address` | `GET /drives/{drive-id}/items/{item-id}/workbook/worksheets/{id|name}/range(address='{A1:B2}')` | Get range |
| `msm excel workbook range update --drive-id --item-id --sheet --address --body` | `PATCH /drives/{drive-id}/items/{item-id}/workbook/worksheets/{id|name}/range(address='{A1:B2}')` | Update range |
| `msm excel workbook session create --drive-id --item-id --persist` | `POST /drives/{drive-id}/items/{item-id}/workbook/createSession` | Create session |

### search (Microsoft Search)

| Command | Graph Endpoint | Description |
| --- | --- | --- |
| `msm search query --body` | `POST /search/query` | Search across Microsoft 365 data |
| `msm search query --entity driveItem --q "..."` | `POST /search/query` | Helper wrapper for common entityTypes |

### intune (device management)

| Command | Graph Endpoint | Description |
| --- | --- | --- |
| `msm intune managed-device list` | `GET /deviceManagement/managedDevices` | List managed devices |
| `msm intune managed-device get --id` | `GET /deviceManagement/managedDevices/{id}` | Get managed device |
| `msm intune managed-device delete --id` | `DELETE /deviceManagement/managedDevices/{id}` | Delete managed device (beta-only) |
| `msm intune managed-device sync --id` | `POST /deviceManagement/managedDevices/{id}/syncDevice` | Sync device |
| `msm intune managed-device retire --id` | `POST /deviceManagement/managedDevices/{id}/retire` | Retire device |
| `msm intune managed-device wipe --id` | `POST /deviceManagement/managedDevices/{id}/wipe` | Wipe device |

## Output and Pagination

- All list commands support `--top`, `--select`, `--filter`, and `--search` where supported by Graph.
- When `@odata.nextLink` is present, `--all` will paginate automatically.

## Implementation Notes (Addenda)

### OneDrive / SharePoint files
- `item upload` is for small files (<=250MB) using `PUT .../content`.
- `item upload-large` always uses `createUploadSession` and must chunk/resume. Retries should resume from the last confirmed byte range.
- `download` returns binary content; allow `--out` path and bypass JSON pretty-printing.
- For list/create/update, accept `--select` and `--expand` for metadata-heavy scenarios.

### OneNote
- `page create` and `page update` require HTML body with correct Content-Type (`text/html` or `application/xhtml+xml`).
- `page get-content` returns binary/HTML; must allow `--out` and avoid JSON formatting.
- Attachments and multipart are not required for v1; treat as future extension.

### Excel
- Workbook APIs require a file in OneDrive/SharePoint; `--drive-id` + `--item-id` are mandatory.
- Sessions (`createSession`) should support `--persist` and the returned `workbook-session-id` header should be reused by subsequent commands.
- `range update` should accept a JSON body with `values`, `formulas`, or `numberFormat` and pass through unchanged.

### Microsoft Search
- `search query --body` is the canonical path; the `--entity`/`--q` helper should build a valid `requests` payload.
- For large results, rely on Graph pagination within search responses instead of `@odata.nextLink`.

### Intune
- All Intune commands require admin scopes and appropriate Intune licenses; surface permission errors clearly.
- `managed-device delete` is beta-only and should require `--beta`.

### Outlook Calendar
- `calendar view` should be preferred for time-range queries; use `events` for CRUD on a single event.

## Beta and Preview

- `--beta` must be explicitly passed to use Graph beta endpoints.
- Preview-only services remain excluded from official support, except Intune which is officially supported.

## Error Handling Principles

- Surface Graph error responses as JSON by default.
- Return non-zero exit code on non-2xx responses.
- Preserve `request-id` and `client-request-id` for support workflows.
