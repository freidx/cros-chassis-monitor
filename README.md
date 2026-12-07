# CrOS/FW Chassis Monitor
> should be compatible with crOS laptops, tested on framework laptop - basically just shuts off the laptop instantly if the chassis is opened while the laptop is powered on, security/safety use case.

> ⚠️ chassis detection may cause rebooting unexpectedly, consider only starting the service before enabling it to check data is fetched correctly.

---
As a binary (required for service)

1. `go build -o chassis-monitor .`
2. `sudo mv chassis-monitor /usr/local/bin/chassis-monitor`
3. `sudo chmod 700 /usr/local/bin/chassis-monitor`
---
As a service

4. `sudo nano /etc/systemd/system/chassis-monitor.service`
```
[Unit]
Description=CrOS/FW Chassis Monitor
After=multi-user.target

[Service]
Type=simple
ExecStart=/usr/local/bin/chassis-monitor
Restart=always
RestartSec=3
User=root

[Install]
WantedBy=multi-user.target
```
5. `sudo systemctl daemon-reload`
6. `sudo systemctl enable --now chassis-monitor.service`
7. Confirm it's `active (running)` when running `sudo systemctl status chassis-monitor.service`
---
### Tamper alerts

The EC keeps chassis counters in battery backed RAM, so opens are recorded even while the laptop is off. On first start the current counters are saved as a baseline in `/var/lib/chassis-monitor/baseline.json`. If they change afterwards (opened while off, opened while suspended, or the RTC coin battery was removed) the service logs it to the journal, sends a `wall` message and a desktop notification to each logged in user. It keeps alerting, including across reboots, until acknowledged.

- `sudo chassis-monitor status` shows the EC counters vs the baseline
- `sudo chassis-monitor ack` accepts the current state as the new baseline
