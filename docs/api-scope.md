# msmcli API Scope (Draft)

Date: 2026-02-23

Base API
- Microsoft Graph REST API v1.0 as the default stable surface.
- Microsoft Graph beta only when a required operation is not in v1.0.
- Auth via Microsoft identity platform OAuth 2.0 (device code flow for CLI).

Service Coverage (v1.0 unless noted)

Identity (Entra ID)
- Users: read current user (`/me`), list/get users (`/users`), update user (`/users/{id}`).
- Groups: list/get groups (`/groups`), group members (`/groups/{id}/members`).

SharePoint + OneDrive
- Sites: list/search sites (`/sites?search=`), get site by ID or path (`/sites/{id}` or `/sites/{hostname}:/sites/{path}`).
- Lists: list lists (`/sites/{id}/lists`), list items (`/sites/{id}/lists/{id}/items`), create/update list items.
- Drives (document libraries): list drives (`/sites/{id}/drives`), drive root (`/drives/{id}/root`).
- Drive items (files/folders): list children (`/drives/{id}/items/{id}/children`), upload small files, update metadata, delete.
- Permissions/sharing: invite or create sharing links for drive items.

Teams
- Teams: list joined teams (`/me/joinedTeams`), get team (`/teams/{id}`), create team (`/teams`).
- Channels: list/create channels (`/teams/{id}/channels`).
- Channel membership: list channel members (`/teams/{id}/channels/{id}/members`).
- Messages: list channel messages (`/teams/{id}/channels/{id}/messages`), send channel message, list chat messages (`/chats/{id}/messages`), send chat message.
- Files: resolve channel files folder (`/teams/{id}/channels/{id}/filesFolder`).

Exchange (Outlook)
- Mail: list/get messages (`/me/messages`), create draft, send mail (`/me/sendMail`), move/copy/delete.
- Calendar: list/get calendars (`/me/calendars`), list/create/update events (`/me/events`), get free/busy.
- Contacts: list/get contacts (`/me/contacts`), create/update contact, contact folders.

OneNote
- Notebooks/sections/pages: list and create notebooks, list sections, list/create pages.

Excel
- Workbooks: list workbooks in OneDrive/SharePoint, read/update worksheet ranges, create tables.

Search
- Microsoft Search API: search across Outlook and SharePoint/OneDrive (`/search/query`).

Intune (Device Management)
- Managed devices: list/get devices (`/deviceManagement/managedDevices`), actions (sync, retire, wipe).
- Device configurations/compliance policies: list/get/apply policies.

Notes
- Preview/management-only areas (Windows Update, Lighthouse, Backup Storage, etc.) are not official in v1.0. They are beta-only or require elevated admin scopes and are therefore out of scope for the first release.
- Intune is an exception and is included as an official supported area (admin scopes still required).
