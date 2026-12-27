# [bot.shpx.dev](https://bot.shpx.dev)

Self-hosted WhatsApp bot really open source. Powered by [baileys](https://github.com/WhiskeySockets/Baileys).

## Deployment (server with Docker)

Requirements: Docker and the Compose plugin.

```bash
git clone https://github.com/shpxdev/bot.shpx.dev.git /opt/bot
cd /opt/bot
cp .env.example .env
nano .env                      # number, DATA_DIR
sudo mkdir -p /opt/raganork-data
sudo chown "$USER": /opt/raganork-data
docker compose up -d --build
docker logs -f bot-shpx        # the pairing code is printed here
```

On your phone: WhatsApp → Linked devices → Link a device → Link with phone number instead, then enter the code shown.

The session is saved in the database (`$DATA_DIR/bot.db`): restarts and rebuilds do not ask for a new code.

Preferably use a **secondary WhatsApp number**. Unofficial clients go against WhatsApp's terms, and an account can be restricted or banned if its looks automated.

### Useful commands

```bash
docker compose ps
docker logs --tail 100 bot-shpx
docker compose restart
docker compose down
```

## Updates

In this repository (your own):

```bash
cd /opt/bot
git pull origin main
docker compose up -d --build
```

- **Dependabot** opens pull requests for dependencies. `deps-check` must be green before merging. Baileys gets its own pull request, to be tested with a secondary account.
- **sync-upstream** merges the original repository into a review branch every week. Review the diff: new network calls, new backend functions (`.ci/known-backend-calls.txt`), updater changes.
- Major versions of `jimp`, `protobufjs`, `pm2` and `simple-git` are ignored on purpose: their API changes and breaks the code.

## Backup

Stop the container before copying the database:

```bash
docker compose stop
cp /opt/raganork-data/bot.db /opt/raganork-data/bot.db.manual-$(date +%F)
docker compose start
```

## Configuration

Set variables in `.env` or in the `environment` section. The full list of bot settings is in `readme.md` (Configuration section).

| Variable | Purpose |
| --- | --- |
| `PAIRING_NUMBER` | Number to link, international format without `+` |
| `SESSION` | `pair` (code) or `qr` |
| `DATA_DIR` | Database folder on the host |
| `TZ` | Time zone |
| `AUTO_UPDATE` | Choose `true` only if you deploy directly on your host, if you use Docker set `false` |

Also not run the bot's `.update` command on docker for the same reason.



Modified, unofficial version of [Raganork-MD](https://github.com/souravkl11/raganork-md) by Sourav K, published under GPL-3.0 with the additional terms in the `NOTICE` file (see `LICENSE` and `NOTICE`).

#### Changes from the original

- `core/private.js` (an obfuscated proprietary module that called the author's private backend) replaced with a neutral module: calls to that backend (sessions, announcement feed, third-party APIs) are removed.
- Direct login with a pairing code or QR code (`SESSION=pair` / `qr`), no third-party session generator linked to a proprietary server.
- Automatic bot updates disabled (`AUTO_UPDATE=false`).
- Docker deployment (`Dockerfile.fork`, `compose.yml`).
- GitHub CI: plugin load test, dependency tracking (Dependabot), weekly sync with the upstream repository.

#### Unavailable features

Features that went through the author's proprietary backend won't work: TikTok, Instagram, Facebook, Pinterest and Spotify downloaders, lyrics, music recognition, some TTS voices, `attp`, webp to mp4 conversion. The rest of the bot (groups, antispam, antidemote, scheduling, filters, warnings) does not depend on that module.

> [!WARNING]
> This project is provided "as is", without warranty of any kind (see the GPL-3.0 `LICENSE`, sections 15 and 16). It is not affiliated with, endorsed by or connected to WhatsApp or Meta Platforms, Inc.
>
> It relies on an unofficial client (Baileys) that implements the WhatsApp Web protocol without WhatsApp's approval. Using unofficial clients goes against WhatsApp's Terms of Service. **Your WhatsApp account can be restricted or permanently banned, with no warning, even with moderate use.** This risk is known and accepted by anyone running this bot, and it is higher with high-volume sending, messages to people who do not know you, and repeated automated group actions.
>
> You use this software entirely at your own risk. The maintainers and contributors are not responsible for banned or restricted accounts, lost chats, contacts or data, or any other damage resulting from its use. Use a secondary number you can afford to lose, and do not use the bot for spam, unsolicited bulk messages or scraping. You are also responsible for complying with the laws that apply to you, including the privacy of the people you message and moderate.


## Security

Use these tips to avoid getting your WhatsApp account stolen.
- Never commit `.env` or `*.db` files.
- Set `DISABLE_EVAL=true` in `.env` to disable execution of messages prefixed with `>`.
- `plugins/external-plugin.js` can install code from a URL: only use it for code you have reviewed.
- and if you do some customisation of this bot, only install Baileys from the official `baileys` package (WhiskeySockets/Baileys repository), with the version pinned in `package.json`.
