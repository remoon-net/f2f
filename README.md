# we local

English | [中文](./README.zh.md)

**we local** lets you share your personal home page and services running on your own machine with friends, and browse theirs in return. All connections are established through existing friend relationships — direct first, with automatic relay fallback.

## Why we local

I want a network where people can communicate freely — not shaped by big tech censorship or platform rules. Rather than handing content to centralized platforms, keep your home page and services in your own hands and share them only with friends you trust: connections are made directly between the two sides, with no third-party server to trust.

## What it does

- **Add friends**: generate an invite link or QR code; your friend scans/opens it and enters a 6-digit confirmation code to pair.
- **Personal home page**: set your avatar, name and bio so friends can open your page directly.
- **Share local services**: add services running on your machine (blogs, file shares, dev services, etc.) to a list, and friends can reach them via dedicated addresses.
- **Browse friends**: see friends' home pages and the services they choose to share with you on the home screen.
- **Desktop and mobile**: the desktop app lives in your system tray; the Android app provides a list of entry points and keeps local services running in the background.

## Installation

Download the package for your platform from the project releases:

| Platform | Package |
|---|---|
| Windows | `we-local-setup-<version>-amd64.exe` |
| Linux | `we-local_<version>_amd64.deb` |
| Android | `we-local-<version>-<arch>.apk` (pick `arm64-v8a`, `armeabi-v7a`, or `x86_64` for your device's architecture) |

## Getting started

1. Launch **we local**. On desktop a tray icon appears and local services start running in the background; on Android the home screen lists the entries you can open.
2. Open the admin panel at `http://we-net.localhost:7799/`. On desktop you can simply click the tray icon.
3. The initial admin account is `admin@we-net.localhost` with password `admin@we-net.localhost`; please change it soon after logging in to the backend (`http://we-net.localhost:7799/_/`).
4. Fill in your home page details under **Settings**, and add the local services you want to share under **Services**.
5. Go to **Friends** to generate an invite link for a friend, or open an invite you received to pair.

The bundled local service listens on port `7799` by default; you can change it in the desktop tray / Android settings.

## How to access

Once paired, all addresses end with `.localhost` and can be opened directly in your local browser:

| What you want | Address |
|---|---|
| Admin panel | `http://we-net.localhost:7799/` |
| My home page | `http://we.localhost:7799/` |
| Services I share | `http://<service-name>.we-net.localhost:7799/` |
| Friend's home page | `http://<friend-alias>.we.localhost:7799/` |
| Services a friend shares | `http://<service-name>.<friend-alias>.we.localhost:7799/` |

## Where data is stored

All configuration and friend information is stored locally in your user directory and is never uploaded to any third party:

- Linux: `~/.config/we-local/pb_data`
- Windows: the current user's application data directory
- Android: the app's private data directory

## FAQ

- **A service in a friend's list won't open?** Make sure the friend is online and has enabled that service, and that their profile for you allows access to it.
- **Android drops the connection a few minutes after going to the background?** Some systems (e.g. Xiaomi HyperOS) freeze background apps. Allow **we local** in the system's autostart settings and set its battery policy to unrestricted.

## Documentation

- Changelog: [CHANGELOG.md](./CHANGELOG.md)
- Development and build guide (Chinese): [docs/development.md](./docs/development.md)
- Requirements and acceptance criteria (Chinese): [SPEC.md](./SPEC.md)
- Development conventions and notes (Chinese): [AGENTS.md](./AGENTS.md)

## License

GNU General Public License v3.0 — see [LICENSE](./LICENSE).
