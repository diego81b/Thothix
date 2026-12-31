# Keycloak

Thothix ships a Keycloak 26.8.4 with a versioned realm, [`keycloak/thothix-realm.json`](../keycloak/thothix-realm.json). The API still signs users in with Clerk: it starts accepting Keycloak tokens with [issue 31](https://github.com/diego81b/Thothix/issues/31).

## Development

`npm run dev` starts Keycloak on `127.0.0.1:8081`, in the `keycloak` database of the development Postgres. It is ready after about a minute.

| What                    | Where                                          |
| ----------------------- | ---------------------------------------------- |
| Administration console  | <http://localhost:8081/admin> (`admin` / `admin`) |
| Realm                   | <http://localhost:8081/realms/thothix>         |
| Sign in as a test user  | <http://localhost:8081/realms/thothix/account> |

Use `localhost`, not `127.0.0.1`: the sign-in fails on `127.0.0.1`.

In development, `thothix-web` returns after sign-in only to addresses under `http://localhost:30001`, the default of `THOTHIX_WEB_URL` in the realm file.

Each test user has a password equal to its name. These users exist in development only.

| User       | Role               |
| ---------- | ------------------ |
| `admin`    | `thothix-admin`    |
| `manager`  | `thothix-manager`  |
| `user`     | `thothix-user`     |
| `external` | `thothix-external` |

### Existing database volume

Postgres creates the `keycloak` database only when its volume is empty. If you already have a development volume, Keycloak keeps restarting and `npm run dev:logs` shows `database "keycloak" does not exist`. Create the database once, with the stack running. This keeps your data, and Keycloak recovers by itself.

```bash
docker exec thothix-postgres-dev sh -c 'createdb -U $POSTGRES_USER keycloak'
```

The command is written for bash and PowerShell.

`docker compose -f docker-compose.yml -f docker-compose.dev.yml down -v` deletes the Postgres volume, so it deletes the Keycloak data too.

## Changing the realm

Keycloak imports the realm file only when the realm does not exist. A change to the file does not reach a Keycloak that already started.

- **Development:** delete the `thothix` realm in the administration console, then run `docker restart thothix-keycloak-dev`. Users you created in that realm are lost, the test users come back.
- **Production:** apply the same change by hand in the administration console. Do not delete the realm: its users go with it.

## Production

[`docker-compose.keycloak.yml`](../docker-compose.keycloak.yml) is separate from the Thothix stack and optional: skip it if you already have an OpenID Connect provider.

### Requirements

- The external Docker network `coolify`. Outside Coolify, create it with `docker network create coolify`.
- A Postgres reachable on that network, with a database and a user dedicated to Keycloak. The user must own the database:

  ```sql
  CREATE USER keycloak WITH PASSWORD 'choose-a-password';
  CREATE DATABASE keycloak OWNER keycloak;
  ```

- A reverse proxy on the `coolify` network that terminates HTTPS. The compose file publishes no port and sets only the Traefik service port, 8080. The routing rule for the host name comes from Coolify or from your proxy configuration.
- The repository files on the server: the container mounts `keycloak/thothix-realm.json` from them.

Keep only trusted containers on the `coolify` network. They reach Keycloak without going through the proxy and can forge the forwarded headers it trusts.

### Variables

Set these in `.env.prod` on the server, or in the Coolify variables. All are required, and Compose stops with the name of a missing or empty one. In `.env.prod`, put a value that contains `$` between single quotes.

| Variable                      | Value                                                        |
| ----------------------------- | ------------------------------------------------------------ |
| `KC_DB_URL_HOST`              | Host name of the Postgres server                             |
| `KC_DB_URL_DATABASE`          | Database dedicated to Keycloak                               |
| `KC_DB_USERNAME`              | Database user                                                |
| `KC_DB_PASSWORD`              | Database password                                            |
| `KC_BOOTSTRAP_ADMIN_USERNAME` | Initial administrator                                        |
| `KC_BOOTSTRAP_ADMIN_PASSWORD` | Initial administrator password: random, 20 characters or more |
| `KC_HOSTNAME`                 | Full public address of Keycloak, `https://auth.example.com`  |
| `THOTHIX_WEB_URL`             | Public address of the web application, `https://app.example.com` |

Write `THOTHIX_WEB_URL` as `https://` and the host, with no final `/` and no `*`: a wildcard in the host lets the sign-in code reach other sites. Keycloak reads it only at the first import. To change it later, edit the valid redirect URIs of the `thothix-web` client in the console.

### Start

```bash
docker compose --env-file .env.prod -f docker-compose.keycloak.yml up -d --wait
```

`down` needs the same `--env-file` option.

### After the first start

1. Check that the realm exists, with your own host name:

   ```bash
   curl -f https://auth.example.com/realms/thothix
   ```

   A missing realm usually means the realm file was not on the server: the container can start anyway, and Docker may create an empty directory in its place. Remove that directory, restore the file and run the start command again with `--force-recreate`.

2. In the `master` realm, turn on brute force detection (**Realm settings**, **Security defenses**). The realm file protects only the `thothix` realm.
3. In the `master` realm, create a personal administrator, give it the `admin` role and require a second factor (required action **Configure OTP**). Sign in with it.
4. Delete the initial administrator. A restart does not create it again. The two `KC_BOOTSTRAP_ADMIN_*` variables must still have a value.
5. In the `thothix` realm, add the password policies **Minimum length** `12` and **Not username** (**Authentication**, **Policies**, **Password policy**), before you create users. The realm file cannot hold them: Keycloak would refuse to import the development test users and would not start.
6. The administration console answers on the same public address as the sign-in pages. Restrict `/admin` on the reverse proxy when you create the environment ([issue 24](https://github.com/diego81b/Thothix/issues/24)).

## Token contract

[Issue 31](https://github.com/diego81b/Thothix/issues/31) (API) and [issue 32](https://github.com/diego81b/Thothix/issues/32) (Active Directory) rely on these names.

| Element     | Value                                                                                  |
| ----------- | -------------------------------------------------------------------------------------- |
| Realm       | `thothix`                                                                               |
| Web client  | `thothix-web`: public, authorization code with PKCE (`S256`)                            |
| API client  | `thothix-api`: bearer only, no sign-in and no secret                                    |
| Realm roles | `thothix-admin`, `thothix-manager`, `thothix-user`, `thothix-external`                  |
| `iss`       | `<KC_HOSTNAME>/realms/thothix`, in development `http://localhost:8081/realms/thothix` |
| `aud`       | A string or a list: check that it contains `thothix-api`                                |
| `azp`       | `thothix-web`                                                                           |
| `roles`     | Top level list of role names                                                            |
| Lifetime    | 5 minutes                                                                               |
| Identity    | `sub`, `name`, `email`                                                                  |

A token of `thothix-web` carries only the four `thothix-*` roles, so it does not work on the account API of Keycloak. The client cannot ask for `offline_access` either: Keycloak answers `error=invalid_scope`. The account console keeps working: it signs in with its own client. A consumer ignores the roles it does not know.

A refresh token works only once: each refresh returns a new one. Using an old one again fails and also invalidates the newest one, so the user must sign in again: the web application must not run two refreshes in parallel.
