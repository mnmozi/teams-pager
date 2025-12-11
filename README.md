# Teams Pager

A CLI tool to send notifications to Microsoft Teams channels and initiate voice calls to users via the Microsoft Graph API.

## Why This Exists

This project was created as a cost-effective alternative to PagerDuty. The company didn't have budget for a dedicated paging solution, but we had access to Microsoft Teams. So I built this tool to fill that gap.

The binary is designed to be triggered by monitoring solutions (e.g., Prometheus, Zabbix, Nagios) when an outage is detected or human intervention is required. It sends an alert to a Teams channel and can optionally call on-call engineers directly.

This can definitely be improved, but it worked well for my use case.

## Features

- Send MessageCard notifications to Teams channels via webhook
- Initiate audio calls to users via Microsoft Graph API
- Customizable message appearance (color, title, subtitle, text)
- Optional URL buttons in messages

## Prerequisites

- Go 1.19+
- Microsoft Teams webhook URL
- Azure AD application credentials (for call functionality)

## Environment Variables

### Required for messaging:
```bash
export TEAMS_WEBHOOK="your-teams-webhook-url"
```

### Required for calling (-c flag):
```bash
export TENANT_ID="your-azure-tenant-id"
export CLIENT_ID="your-azure-client-id"
export CLIENT_SECRET="your-azure-client-secret"
```

### Optional:
```bash
export SCOPE="custom,scopes,if,needed"
```

## Installation

```bash
go build -o teams-pager main.go
```

## Usage

### Send a notification message:
```bash
./teams-pager -title "Alert" -text "Server is down!" -color "FF0000"
```

### Send a message with a button:
```bash
./teams-pager -title "New Deployment" -text "Version 1.2.0 deployed" -url "https://example.com" -urlname "View Details"
```

### Send a message and call users:
```bash
./teams-pager -c -username "John Doe,Jane Smith" -userid "user-id-1,user-id-2" -title "Urgent" -text "Critical issue!"
```

## Flags

| Flag | Default | Description |
|------|---------|-------------|
| `-color` | `0076D7` | Theme color for the message card (hex) |
| `-summary` | `Alert` | Summary text for the message |
| `-title` | `Notification` | Activity title |
| `-subtitle` | `Today` | Activity subtitle |
| `-text` | `This is a sample text message` | Message body |
| `-url` | `` | URL for an action button |
| `-urlname` | `Go to URL` | Label for the URL button |
| `-username` | `` | Comma-separated display names for calls |
| `-userid` | `` | Comma-separated user IDs for calls |
| `-c` | `false` | Enable calling users (requires username and userid) |

## Finding User IDs

To find a user's ID and display name:
1. Visit [Microsoft Graph Explorer](https://developer.microsoft.com/en-us/graph/graph-explorer)
2. Sign in and run a GET request to `https://graph.microsoft.com/v1.0/me`

## Finding Team and Channel IDs

Follow the guide at [Powell Software](https://support.powell-software.com/hc/en-us/articles/10212114162578-TIPS-How-to-find-a-team-id-and-a-channel-id-in-Microsoft-Teams) to find your Team ID and Channel ID.

## License

Internal use only.
