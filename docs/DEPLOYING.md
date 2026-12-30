# Deploying the app

The app runs on a server that someone else looks after: the platform owner.
Building the app falls to you; putting it on the server falls to them. This
page sets out what each of you does.

## What you do

1. **Get CI green on `main`.** Every push to `main` builds the image and
   publishes it as `ghcr.io/<owner>/<repo>`, tagged `main` and
   `sha-<commit>`. The app is ready to hand over once the CI run on `main`
   has passed.
2. **Fill in the design docs.** `design-docs/_index.md` says what the app is
   for, who uses it and who decides its rules. If the app holds personal or
   health information, `design-docs/privacy.md` and the `/privacy` page must
   say what it holds and for how long.
3. **Check `backbar.yaml`.** The data class must be honest, and every outside
   service the app talks to must be listed.
4. **Check who can pull the image.** Run `make image-access`. An image
   from a public repository is public, and the server pulls it without
   signing in. An image from a private repository is private: the server
   must be signed in to GHCR with a token that can read it, as "A private
   image" below describes, and the platform owner's account needs read
   access to the package (on GitHub: Packages, then the image, then Package
   settings) so that the server's update bot can see new builds. An image
   in the same organisation as the server's token needs no extra access.
5. **Send the platform owner the handover.** Include the repository,
   the verified image digest, Monitor’s public address and the names of
   the [settings](../deploy/apps/monitor/.env.example) it needs.
   If a website reads Monitor’s API from a browser, confirm its origin
   for `SITE_ORIGIN`.

Never send a secret by email or chat. Settings such as API keys are entered
on the server by the platform owner, or handed over in person.

## What the platform owner does

**Before upgrading.** Monitor sends no mail. Remove
`EMAIL_BACKEND`, `EMAIL_FROM`, `SMTP_HOST`, `SMTP_USER` and `SMTP_PASS` from
the app's encrypted settings file. The app refuses to start if any retired
setting remains, including an empty value.

These steps run in the server repo, as the scaffold's
`docs/04-server-repo.md` describes. The scaffold's
`docs/16-working-on-a-server.md` covers settings and one-off commands on the
server in detail (https://github.com/backbar-dev/machine/blob/main/docs/16-working-on-a-server.md).

1. **Add Monitor first.** Copy `deploy/apps/monitor/` to `apps/monitor/`
   in the server repository. Use the [supplied Compose file](../deploy/apps/monitor/docker-compose.yml).
   It mounts `/var/lib/backbar-monitor/public` read-only at `/evidence`
   in the `monitor` service. Keep `EVIDENCE_DIR=/evidence`. Machine’s
   app generator omits this mount.
   Set the image to `ghcr.io/backbar-dev/monitor:main@sha256:<digest>`
   with the verified digest.
   Add `- apps/monitor/docker-compose.yml` to the `include:` list in
   the root `docker-compose.yml`. If the image is private, the server must
   be signed in to GHCR before the first deploy, as "A private image" below
   describes.
2. **Render the routes.** Run
   `bash scaffold/docker/render-caddy-routes.sh && git add .generated`. The
   app's `.caddy` file is generated from its routes, so it is copied as it
   is and never edited in the server repo.
3. **Let Renovate follow it.** If the image is outside the namespaces in
   `renovate.json5`'s first-party list, add it there. Renovate then proposes
   each new digest of the `main` tag, CI in the server repo checks it, and
   Renovate merges it.
4. **Turn on push to deploy.** Add the repository secret
   `RENOVATE_DISPATCH_TOKEN` to the app's repository
   (`gh secret set RENOVATE_DISPATCH_TOKEN -R <owner>/<repo>`); the scaffold's
   `docs/04-server-repo.md`, "Push to deploy for a first-party app",
   describes the token. Each push to `main` then reaches every server that
   runs the app in about fifteen minutes. Without it, new images wait for
   Renovate's daily run.
5. **Settings.** Set each name from `.env.example` in the server repo's
   encrypted file, `secrets/apps/<name>/.env.sops`, one at a time:
   `printf '%s' "$VALUE" | bash scripts/set-app-secret.sh <name> <KEY>`, or
   `--prompt` to type it unseen. `PUBLIC_URL` is the app's address. Nothing
   is edited on the server: the deploy renders the file there.
6. **Roles.** Once the app is deployed, the sign-in service's admin pages
   list it with the roles from its snippet. Give each role to the people the
   author named: a domain group, a list or named people.
7. **Group members.** If `backbar.yaml` lists groups under `members`, the
   app's snippet carries a `scaffold-members` line, and the route renderer
   adds the app to the gateway's list of readers by itself. The only secret
   is a token shared by the app and the gateway (the name upper-cased, with
   `-` as `_`):

   ```bash
   T=$(openssl rand -hex 32)
   printf '%s' "$T" | bash scripts/set-app-secret.sh auth MEMBER_READER_TOKEN_<NAME>
   printf '%s' "$T" | bash scripts/set-app-secret.sh <name> GATEWAY_MEMBERS_TOKEN
   unset T
   ```

   Set `GATEWAY_MEMBERS_URL=http://auth-members:8081` in the app's settings
   the same way. The renderer also gives the app a private network to the
   gateway; never add the app to `auth_proxy`, and never publish port 8081.
   After deploying,
   `sudo docker exec deploy-<name>-1 /app -members <group>` on the server's
   admin alias shows what the app receives.
8. **Backups.** If the app holds anything worth keeping, set the names from
   `backup.env.example` with `set-app-secret.sh --backup <name> <KEY>`, which
   writes `secrets/backup/services/<name>.env.sops`. The deploy installs it
   for restic. Set `BACKUP_PATHS` to the root of the Monitor data volume.
   Keep `SQLITE_SNAPSHOT=true` so Machine takes a consistent copy of the
   database. Set `BACKUP_EXCLUDE` to the `snapshot` folder inside that volume.
   After changing these settings on an existing installation, run a
   backup before relying on a restore.
   After a test restore, compare the tables and rows in `/data/app.db`
   with the ones you backed up. Monitor reads the collector's reports
   separately from `/evidence`.
9. **DNS and deploy.** Point `<subdomain>.<domain>` at the server, then
   commit signed and push. The server deploys the push by itself; the guide
   says how to tell the deploy has finished.
10. **Enable the collector after Monitor is running.** Machine leaves the
    collector off by default. In the server inventory, list the apps to
    show in `monitor_collector_apps` and set `monitor_collector_enabled`
    to `true`. For example, to show only Monitor, use its actual hostname
    in place of `monitor.example.org`.

    ```yaml
    monitor_collector_enabled: true
    monitor_collector_apps:
      - name: monitor
        title: Monitor
        services: [monitor]
        hosts: [monitor.example.org]
    ```

    Apply the inventory with the host play `site-quick.yml`.
    [Check for a new reading](RECIPES.md#trace-a-reading-through-monitor)
    after a change on the server. Confirm the overview reflects that change.

### A private image

The server pulls each image when it deploys. For a private image it must
already be signed in to GHCR, or the deploy fails with "unauthorized".
`make image-access` in the app's repository says whether the image is
private. The sign-in is made once per server and covers every private image
the token can read.

1. Create a classic GitHub token with only the `read:packages` scope (GHCR
   does not accept fine-grained tokens), from an account that can read the
   app's package, and note its expiry date.
2. From your own computer, sign the server in, and store the same token as
   the server repo's `GHCR_READ_TOKEN` repository secret, which its CI uses
   to check the image's provenance. The token is typed unseen and passed on
   stdin, so it appears in no command line on either machine:

   ```bash
   printf 'GHCR token: '; read -rs GHCR_TOKEN; echo
   printf '%s' "$GHCR_TOKEN" | ssh <admin-alias> 'sudo -n docker login ghcr.io -u <github-user> --password-stdin'
   printf '%s' "$GHCR_TOKEN" | gh secret set GHCR_READ_TOKEN -R <owner>/<server-repo>
   unset GHCR_TOKEN
   ```

   `<admin-alias>` is the server's admin SSH alias, and `<github-user>` is
   the account that owns the token. On a server in restricted mode the
   deploy pulls as root, so the sign-in is root's. On a server that is not
   in restricted mode, sign in as the deploy user instead: drop `sudo -n`
   and use the deploy user's alias.

Before the token expires, repeat step 2 with a new one.

### Checking the image's provenance

An image from a public repository carries a signed record of the commit and
workflow that built it. GitHub does not sign one for a private repository on
most plans; such an image still carries its source repository and commit as
labels, which the server repo's provenance check reads. For a signed record,
the signer is the kit's shared CI workflow, so name it when verifying:

```
gh attestation verify oci://ghcr.io/<owner>/<repo>:main --owner <owner> \
  --signer-workflow backbar-dev/circuit/.github/workflows/app-ci.yml
```

### An app with sensitive information

If `backbar.yaml` says `data_class: health`, the app shows a prototype banner on
every page until `compliance/health-attestation.md` exists in its
repository. Before real sensitive information goes in, the server must
meet the tripwire in its compliance pack: hosting in the jurisdiction the server's compliance pack requires, TOTP for
administrators and encryption at rest. The attestation records that it does.
