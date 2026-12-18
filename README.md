# Na Rasla Bot

![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)

A simple “save now, read later” Telegram bot.

Send the bot an Instagram, YouTube, or other web link in a private chat to save it to your list. Later you can get a random link, see your list, or delete items.

## Features
- Send a link in private or use `/save@<botname> <url>` in a group.
- `/rnd` — send one random saved page (and remove it from your list)
- `/list` — show saved pages (up to 20)
- `/del` — delete by number or by exact URL
- `/autopush` — enable/disable daily auto-send
- Uses SQLite for persistent storage

## Commands
- `/help` — show help
- `/save <url>` — save a link (required in groups)
- `/rnd` — send & remove random saved page
- `/list` — show your pages
- `/del` — delete:
  - `/del` (shows list)
  - `/del <number>`
  - `/del <url>`
- `/autopush` — daily auto-send control:
  - `/autopush on`
  - `/autopush off`
  - `/autopush status`
  - `/autopush` (toggle)

## Auto-send (daily)
- Auto-send starts enabled after your first private message to the bot. Use `/autopush off` to pause it.
- The scheduler checks every 10 minutes. The first reminder is eligible from noon in Asia/Almaty on a later day. After a delivery, the bot picks the next time randomly between 09:00 and 23:59.
- The bot sends a reminder to the chat where you saved the link and removes the link after delivery. If a group becomes inaccessible, it tries your private chat. Save in a private chat to receive the reminder there.

## Run locally
### 1) Requirements
- Go 1.23.2 or newer and a C compiler for SQLite if building the binary. The Docker image builds with Go 1.26.
- Telegram bot token (from BotFather)
- Telegram bot name (from BotFather)
- (Optional) Docker + Docker Compose

### 2) Configure
Create `.env`:
```env
TG_BOT_TOKEN=your_token_here
BOT_USERNAME=your_bot_username
STORAGE_PATH=./storage.db
```
### 3) Option A: Run with Go (Binary)
- Build: ```go build -o bin/na_raslabot```
- Run: ```bin/na_raslabot```
- Stop: Press **Ctrl + C**

### 4) Option B: Run with Docker Compose
- Build: ```docker compose up --build -d```
- View logs: ```docker compose logs -f```
- Stop the container and keep saved links: `docker compose down`

## Deploy to a VPS

GitHub Actions runs Go vet, tests, and a container smoke test on pull requests and pushes to `main`. Once you set `DEPLOY_ENABLED` to `true`, a successful run on `main` deploys that commit over SSH. The VPS builds the image with Docker Compose. The bot uses outbound Telegram polling, so it needs no public HTTP port or domain.

1. Install Git, Docker Engine, and the Docker Compose plugin on the VPS. As the SSH deploy user, confirm that `docker version` reaches the daemon and clone this repository.

   ```sh
   deploy_path="$HOME/narasla_bot" # Change this to your checkout directory if needed.
   git clone https://github.com/TerZoro/narasla_bot.git "$deploy_path"
   cd "$deploy_path"
   umask 077
   touch .env
   chmod 600 .env
   ${EDITOR:-vi} .env
   ```

   Set `TG_BOT_TOKEN` from BotFather and `BOT_USERNAME` without the leading `@`. Compose sets the storage path inside the container.

2. Add a dedicated SSH public key to the deploy user's `~/.ssh/authorized_keys`. Under **Settings → Environments**, create `production` and allow deployments from the `main` branch only. Add these secrets to that environment.

   | Secret | Value |
   | --- | --- |
   | `VPS_HOST` | The VPS hostname or IP address |
   | `VPS_USER` | The VPS SSH login |
   | `VPS_PORT` | The SSH port if it differs from 22 |
   | `VPS_DEPLOY_PATH` | The absolute path to the checkout. Leave unset for `~/narasla_bot` under the deploy user's home. |
   | `VPS_SSH_KEY` | The private half of the deploy key |
   | `VPS_KNOWN_HOSTS` | The VPS SSH host key in `known_hosts` format. Verify the fingerprint using the VPS console. Use `[host]:port` for a non-default port. |

3. Under **Settings → Secrets and variables → Actions → Variables**, set `DEPLOY_ENABLED` to `true`.
4. Run **Bot CI/CD** from the **Actions** tab on `main`. Send the bot `/start`, a link, and `/list` in a Telegram DM to confirm the live deployment.

The VPS keeps SQLite in the `na_raslabot_data` Docker volume across container rebuilds. If the old bot uses that volume on the same VPS, stop its existing container with `docker compose down` from its old checkout before switching over. Use one running poller per bot token. Run `docker compose logs -f` from the VPS checkout to view the bot's logs.
