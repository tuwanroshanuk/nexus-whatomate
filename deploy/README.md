# Whatomate on a 1 GB Dokploy VPS

Use `deploy/dokploy-compose.yml` in the existing Whatomate Compose project, with the existing project name, volumes, domain, environment values, and secrets. Keep Traefik pointing at port `8080`. Back up PostgreSQL before replacing an existing deployment, since the migration service runs when the release is deployed.

## Deploy the prebuilt image

1. Wait for **Build develop image** in GitHub Actions to publish the release to GitHub Container Registry. The workflow runs on pushes to `main` and publishes a `sha-<full commit SHA>` tag for each build. The `develop` tag follows the default branch.
2. Give the VPS access to the package. If the package is private, authenticate the Docker client that runs Dokploy deployments with a GitHub token that can read the package. Public packages can be pulled anonymously.
3. Set `WHATOMATE_IMAGE=ghcr.io/tuwanroshanuk/nexus-whatomate:sha-<full commit SHA>` in the Compose environment and deploy. Both migration and server containers use that image. The VPS pulls the image while GitHub Actions builds the frontend and Go binary.

Docker Engine 25 or newer and Compose 2.20.2 or newer support the startup healthcheck interval used here. A host reboot reuses the local containers and image. PostgreSQL and Redis recover their persistent data, and Whatomate retries connecting while they start. The release migration runs as its own one-shot service. In-flight calls must be redialed after a reboot.

## Memory and call checks

| Setting | Default |
| --- | --- |
| Go-managed memory target | 160 MiB |
| Whatomate PostgreSQL connections | 8 open, 2 idle |
| PostgreSQL shared buffers | 32 MiB |
| Redis data limit | 64 MiB with AOF persistence and `noeviction` |
| Parsed Opus cache | Approximately 12 MiB, populated on demand |

Redis refuses memory-growing writes when it reaches its data limit so queued jobs are protected from automatic eviction. Check `INFO memory` and queue backlog if writes start failing. Redis persistence buffers and background rewrites, local TTS processes, PostgreSQL, WordPress, Traefik, Dokploy, and the OS all use additional RAM. The defaults are a starting point for light simultaneous use. Check swap and available memory on the actual VPS before increasing campaign or call throughput.

The default relay-only mode uses Cloudflare TURN. Set both TURN credentials in Dokploy. If direct ICE is enabled, make sure the configured public IP and the published UDP range match the VPS and firewall. The default range is UDP 50000–50100.

After deployment or a planned reboot, check the Whatomate `/ready` endpoint, your WordPress site, and one incoming and one outgoing WhatsApp call with two-way audio. If you use Android background ringing, include a locked-screen incoming call. Use `docker stats --no-stream` and `free -h` during those checks. A healthy `/ready` means PostgreSQL and Redis responded. Docker Compose reports probe failures, and the restart policy restarts the container after a process exit.

## Inbox and appointment rollout

Deploy the web client and server together after the standard migration. The migration adds per-workspace conversation access, a contact block flag and the board, share, card and appointment tables.

- In **Settings → Users**, choose conversation access when creating, adding or editing a member. New members default to assigned conversations only. Existing memberships use the role default. This gives users with `chat.assign:write` workspace-wide visibility and other users their own conversations. A current direct handoff takes priority over the saved owner. Super admins retain full access.
- In **Chat → ⋮**, blocking pauses messaging and calls within this workspace. Deleting a conversation permanently removes its chat history and notes, preserving the contact, call history and block. An unblocked contact can start a fresh thread.
- **Boards & calendar** starts private. The owner can share with a member or workspace. Cross-workspace sharing requires user management rights in both. Keep shared titles free of personal details. Other workspaces see the title and stage, with no direct chat or appointment details. Local cards follow inbox visibility.
- Drag a card or change its status. A successful agent message moves a new lead to Contacted. Confirming an appointment creates or updates a single card as Booked. Completion moves it to Won. Missing or cancelling moves it to Follow up, unless a newer booking or manual status has taken precedence. Cancelling releases a future slot. Tell the customer about cancellations separately.
- Publish slots in the browser's time zone. Confirmations use the publishing agent's time zone. The server queues WhatsApp messages after confirmation. For customers outside the 24-hour window, sync an approved utility template named `appointment_confirmation` for the sending account. Use a body with one parameter, such as “Your appointment is confirmed for {{1}}.” Omit headers and buttons.
- If sending fails, the booking remains. Check the failure in Calendar and the chat before retrying, particularly if delivery is unknown.
