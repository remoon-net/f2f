
# we local

**English** | [简体中文](./README.zh.md)

**Your services. Your machine. Your friends.**

A personal network for sharing your homepage and local services with friends. Keep your services running on your own devices, and let the people you trust access them without deploying everything to a public server.

[Website](https://we.remoon.net) · [Download](https://github.com/remoon-net/we/releases) · [Issues](https://github.com/remoon-net/we/issues)

## Why we local

Sharing something running on your own computer shouldn't require publishing it to the entire internet.

You might have a personal blog, a file server, a game server, or a development environment that you'd like to share with a few friends. Traditionally, this means configuring public IP addresses, port forwarding, domains, or deploying your services to a cloud server.

**we local gives you another option: share services directly with people you trust.**

Each person has their own homepage and services. Friends can discover and access what you choose to share, while your services remain on your own devices.

## Features

### Video demo

Demonstrates how Waydroid and the Linux desktop establish a connection, and how access policies control which services are accessible.

https://github.com/user-attachments/assets/2ec9acfa-f4fa-45ff-afde-4489fece2978

### Personal homepages

Give yourself a place on the network. Set your name, avatar, title, and bio. Your friends can visit your homepage through a dedicated local address.

### Friend connections

Invite friends using a link or QR code. They enter a six-digit confirmation code to complete pairing. Each friend relationship has its own identity keys and connection configuration.

### Share local services

Expose services running on your machine, such as:

- Personal websites and blogs
- File sharing services
- Game servers
- Development environments
- Self-hosted applications

Add a service, specify its local upstream address, and decide which friends can access it.

### Access control with Profiles

Create different access policies for different groups of friends.

Each Profile controls:

- Which services its friends can access
- Whether connections prefer direct paths, require direct connections, or use relays only

For example, you can let family members access your homepage and photo service, while allowing development partners to access a development environment.

Changes to access policies take effect without requiring friends to pair again.

### Flexible connections

we local supports multiple connection strategies:

- **Auto** — Automatically select between direct and relay connections.
- **Direct only** — Require a direct peer-to-peer connection.
- **Relay only** — Use relay connections instead of direct connections.

Connections can also be established on demand. When enabled for a friend, a connection is created when their services are accessed and automatically disconnected after 120 seconds of inactivity. It does not reconnect in the background until needed again.

### Desktop and Android

- **Windows and Linux:** Run in the system tray and manage your network through a local web interface.
- **Linux Headless:** Run on servers without a desktop environment or graphical dependencies.
- **Android:** Access your homepage, friends, and shared services from the app. A foreground service helps keep local services available in the background.

## How it works

we local builds a network around your existing friend relationships.

1. **Invite** — Generate an invitation link or QR code.
2. **Pair** — Your friend enters the six-digit confirmation code.
3. **Share** — Configure your homepage and the services you want to expose.
4. **Discover** — Browse your friends' homepages and available services.
5. **Connect** — Access shared services through encrypted peer connections.

Connections can use direct peer-to-peer paths or relay infrastructure when necessary. Linkers and STUN servers help establish connectivity across different network environments.

we local is not a general-purpose VPN: it does not create a system-wide IP network or route all your device traffic. It focuses on sharing selected services between friends.

## Installation

Download the latest release for your platform:

| Platform | Package |
| --- | --- |
| Windows | `we-local-setup-<version>-amd64.exe` |
| Linux Desktop | `we-local_<version>_amd64.deb` |
| Linux Headless | `we-local-headless_<version>_amd64.deb` |
| Android | `we-local-<version>-<arch>.apk` |

[**Download the latest release →**](https://github.com/remoon-net/we/releases)

### Android architectures

Choose the APK matching your device:

- `arm64-v8a`
- `armeabi-v7a`
- `x86_64`

### Linux Headless

For servers without a graphical environment, install the dedicated Headless Debian package.

Enable and start the systemd service:

```bash
sudo systemctl enable --now we-local-headless
```

The service is not enabled automatically during installation.

## Getting started

1. Install and launch **we local**.
2. Open the local admin panel at `http://we-net.localhost:7799/`.
   On desktop, you can also click the system tray icon.
3. Log in with the initial administrator account:
   - Email: `admin@we-net.localhost`
   - Password: `admin@we-net.localhost`
4. Change the default password immediately after your first login.
5. Open **Settings** to configure your homepage.
6. Open **Services** to add the local services you want to share.
7. Open **Friends** to invite someone or join an invitation.

The local service listens on port `7799` by default. You can change it in the desktop tray menu or Android settings.

## Accessing your network

After pairing, you can access homepages and services through local `.localhost` addresses.

| Resource | Address |
| --- | --- |
| Admin panel | `http://we-net.localhost:7799/` |
| My homepage | `http://we.localhost:7799/` |
| My shared service | `http://<service-name>.we-net.localhost:7799/` |
| Friend's homepage | `http://<friend-alias>.we.localhost:7799/` |
| Friend's shared service | `http://<service-name>.<friend-alias>.we.localhost:7799/` |

These addresses are intended to be opened from a device running we local. Access to a friend's resources is subject to their Profile permissions and service availability.

## Privacy and security

we local is designed to keep personal services under your control.

- Application configuration and friend records are stored in local application data directories.
- Each friend relationship has its own identity keys and pre-shared key (PSK).
- Peer connections use the encrypted transport provided by the we-local SDK.
- Only enabled services permitted by the friend's Profile are accessible through the tunnel.

Network connectivity may involve signaling, STUN, linkers, and relay infrastructure. Direct connections and relayed connections have different network paths. The infrastructure involved in connection establishment should not be confused with where your application data is stored.

**Important security notes:**

- Change the initial administrator password immediately.
- Do not expose the administration interface to untrusted networks.
- Keep port `7799` protected by your firewall. Do not forward it to the public internet without understanding the security implications.
- Only share services you intend your friends to access.

## Data directory

Application data is stored locally:

| Platform | Location |
| --- | --- |
| Linux | `~/.config/we-local/pb_data` |
| Windows | Current user's application data directory |
| Android | App's private data directory |

For Linux Headless installations, the packaged systemd service uses `/var/lib/we-local-headless` as its state directory.

## FAQ

**Does we local require a public IP address?**

No. Direct connections may work across NAT through the supported connectivity mechanisms. When direct connectivity is unavailable, relay connections can be used as a fallback.

**Is we local a VPN?**

No. It does not create a system-wide VPN or route all device traffic. It provides access to explicitly shared homepages and services.

**Can I control what each friend can access?**

Yes. Assign friends to different Profiles and configure the services allowed by each Profile.

**Why can't I access a friend's service?**

Check that your friend is online, the service is enabled, and their Profile allows you to access it.

**Why does Android lose connectivity in the background?**

Some Android manufacturers restrict background activity. On devices running Xiaomi HyperOS, for example, allow we local in autostart settings and set its battery policy to unrestricted.

## Documentation

- [Changelog](./CHANGELOG.md)
- [Development Guide](./docs/development.md)

## Contributing

Bug reports, feature requests, and contributions are welcome.

[Open an issue](https://github.com/remoon-net/we/issues).

## License

[GNU General Public License v3.0](./LICENSE)
