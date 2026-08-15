# Pal Manager

Manage PalWorld Dedicated Server in Linux.

## Download

Download the prebuilt binary from the [Releases](https://github.com/amiftachulh/pal-manager/releases) page, or build it yourself:

## How to Use

### 1. Build the binary

Run `./build.sh` to build the Pal Manager binary into `bin/pal-manager`.

### 2. Initialize

Set up the configuration file (interactive setup for server path, auto-shutdown, web port & password):

```
pal-manager init
```

This writes the config to `~/.config/pal-manager/config.toml` (or `$PAL_MANAGER_CONFIG_PATH`).

### 3. Start

Launch the Pal Manager web interface and server management:

```
pal-manager start
```

## Run as a systemd service

> **Note:** If you want to run it as a systemd service, don't forget to run `sudo pal-manager init` first, because systemd runs the service using sudo. Change `<username>` and `<path-to-pal-manager>` to match your setup.

Place the example unit file at `/etc/systemd/system/pal-manager.service`:

```ini
[Unit]
Description=Pal Manager
After=network.target

[Service]
Type=simple
ExecStart=<path-to-pal-manager>/pal-manager start
Restart=on-failure
User=<username>
WorkingDirectory=<path-to-pal-manager>
KillMode=process

[Install]
WantedBy=multi-user.target
```

Then enable and start the service:

```
sudo systemctl daemon-reload
sudo systemctl enable pal-manager
sudo systemctl start pal-manager
```
