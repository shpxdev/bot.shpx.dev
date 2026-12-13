# bot.shpx.dev

Bot WhatsApp personnel, auto-hébergé, sans navigateur (client protocole Baileys).

> **Version modifiée, non officielle, de [Raganork-MD](https://github.com/souravkl11/raganork-md) par Sourav K**, publiée sous GPL-3.0 avec les conditions additionnelles du fichier `NOTICE` (voir `LICENSE` et `NOTICE`). Le README d'origine reste dans `readme.md`.

## Modifications par rapport à l'original

- `core/private.js` (module obfusqué qui appelait le backend privé de l'auteur) remplacé par un module neutre : les appels vers ce backend (sessions, flux d'annonces, API tierces) sont supprimés.
- Connexion directe par code d'appairage ou QR (`SESSION=pair` / `qr`), sans générateur de sessions tiers.
- Mises à jour automatiques du bot désactivées (`AUTO_UPDATE=false`).
- Déploiement Docker (`Dockerfile.fork`, `compose.yml`).
- CI GitHub : test de chargement des plugins, suivi des dépendances (Dependabot), synchronisation hebdomadaire avec le dépôt d'origine.

### Fonctions indisponibles

Celles qui passaient par le backend de l'auteur répondent « feature unavailable » : téléchargeurs TikTok, Instagram, Facebook, Pinterest, Spotify, paroles, reconnaissance musicale, certaines voix TTS, `attp`, conversion webp vers mp4. Le reste du bot (groupes, antispam, antidemote, planification, filtres, avertissements) ne dépend pas de ce module.

## Déploiement (serveur avec Docker)

Prérequis : Docker et le plugin Compose.

```bash
git clone https://github.com/SHPXd/bot.shpx.dev.git /opt/bot
cd /opt/bot
cp .env.example .env
nano .env                      # numéro, DATA_DIR
sudo mkdir -p /opt/raganork-data
sudo chown "$USER": /opt/raganork-data
docker compose up -d --build
docker logs -f bot-shpx        # le code d'appairage s'affiche ici
```

Sur ton téléphone : WhatsApp → Appareils connectés → Associer un appareil → Associer avec un numéro de téléphone, puis saisis le code affiché.

La session est enregistrée dans la base (`$DATA_DIR/bot.db`) : les redémarrages et les reconstructions de l'image ne demandent pas de nouveau code.

Utilise de préférence un **compte WhatsApp secondaire**. Les clients non officiels sont contraires aux conditions de WhatsApp et un compte peut être restreint ou banni, surtout avec des envois en volume.

### Commandes utiles

```bash
docker compose ps
docker logs --tail 100 bot-shpx
docker compose restart
docker compose down
```

## Mises à jour

Dans ce dépôt (le tien) :

```bash
cd /opt/bot
git pull origin main
docker compose up -d --build
```

- **Dependabot** ouvre des pull requests pour les dépendances. `deps-check` doit être vert avant de fusionner. Baileys a sa propre pull request, à tester avec un compte secondaire.
- **sync-upstream** fusionne chaque semaine le dépôt d'origine dans une branche de relecture. Relire le diff : nouveaux appels réseau, nouvelles fonctions du backend (`.ci/known-backend-calls.txt`), changements de l'updater.
- Les versions majeures de `jimp`, `protobufjs`, `pm2` et `simple-git` sont ignorées exprès : leur API change et casse le code.

## Sauvegarde

Arrêter le conteneur avant de copier la base :

```bash
docker compose stop
cp /opt/raganork-data/bot.db /opt/raganork-data/bot.db.manual-$(date +%F)
docker compose start
```

## Configuration

Les variables se mettent dans `.env` (lu par `compose.yml`) ou dans la section `environment`. La liste complète des réglages du bot est dans `readme.md` (section Configuration).

| Variable | Rôle |
| --- | --- |
| `PAIRING_NUMBER` | Numéro à lier, format international sans `+` |
| `SESSION` | `pair` (code) ou `qr` |
| `DATA_DIR` | Dossier de la base sur l'hôte |
| `TZ` | Fuseau horaire |
| `AUTO_UPDATE` | Laissé à `false` : l'updater de l'original tirerait le code de son dépôt |

Ne lance pas la commande `.update` du bot, pour la même raison.

## Sécurité

- Ne jamais committer `.env` ni les fichiers `*.db` (déjà ignorés par `.gitignore`).
- N'installer Baileys que depuis le paquet officiel `baileys` (dépôt WhiskeySockets/Baileys), version épinglée dans `package.json`.
- `plugins/external-plugin.js` permet d'installer du code depuis une URL : ne l'utiliser que pour du code que tu as relu.
