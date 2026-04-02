# obed-cli 🚀

**Obed's Personal Cloud and Server Automation Tool**

A modular, production-ready command-line tool that acts as a personal cloud, server, and automation control system, built with Go and Cobra to manage personal infrastructure, Docker environments, and cloud deployments.

---

## 📦 Installation

To install `obed-cli` globally, run:

```bash
npm install -g obed-cli
```

*Note: This requires **Go** and **Node.js** to be installed on your system.*

---

## 🚀 Core Features (MVP)

### 1. System Monitoring (sys)
Get quick insights into your server's health.
- `obed-cli sys info`: Displays OS, Uptime, CPU, and Memory usage.

### 2. Docker Management (docker)
Interact with your containers easily.
- `obed-cli docker ps`: Lists all running Docker containers.

### 3. Server Maintenance (server)
Keep your infrastructure up to date.
- `obed-cli server update`: Performs a safe `apt update` and `apt upgrade`.

---

## 🛠 Usage

Once installed, you can use the tool by typing `obed-cli`:

```bash
obed-cli --help
```

### Example Commands:
```bash
# Get system info
obed-cli sys info

# List Docker containers
obed-cli docker ps

# Update server packages
obed-cli server update
```

---

## 🏗 Roadmap

- [ ] **Network Tools**: `net ip`, `net ports`, `net tailscale`
- [ ] **Cloud Deployment**: `cloud deploy` for WordPress, n8n, Grafana
- [ ] **AI Tools**: `ai ask`, `ai summarize`
- [ ] **Business Operations**: `oftech` company management tools

---

## 📄 License
MIT © Obed
# obed-cli
