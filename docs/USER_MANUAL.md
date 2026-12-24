# QUANTIXA User Manual

QUANTIXA runs AI agents that carry out penetration tests. You describe a target and a goal, approve
the risky steps, and get findings with evidence and a report.

It has two parts:

| Part | What it is | Where it runs |
| --- | --- | --- |
| **Server** | Runs the agents and tools, stores all data, serves the web console | A computer or cloud machine with Docker |
| **Android app** | Opens the server's console on your phone, plus an offline demo | Your phone |

The app does not run tests by itself. Without a server, only its offline demo works.

> **Test only what you are allowed to test.** Get written permission from the system's owner before
> you start, and stay inside the agreed scope. You are responsible for how you use QUANTIXA.

## Contents

1. [Install the server](#1-install-the-server)
2. [First sign-in](#2-first-sign-in)
3. [Connect an AI model](#3-connect-an-ai-model)
4. [Install the Android app](#4-install-the-android-app)
5. [Run your first test](#5-run-your-first-test)
6. [Approve or deny risky actions](#6-approve-or-deny-risky-actions)
7. [Review findings and reports](#7-review-findings-and-reports)
8. [What each menu item does](#8-what-each-menu-item-does)
9. [Look after the server](#9-look-after-the-server)
10. [Fix common problems](#10-fix-common-problems)

## 1. Install the server

You need:

- a computer or cloud machine with [Docker](https://docs.docker.com/get-docker/), including
  Compose v2 and buildx (Docker Desktop has both)
- an API key for an AI model, for example from Anthropic or OpenAI
- ports 8787 and 8788 free

Run:

```bash
git clone https://github.com/psudobeast/artex.git
cd artex
./install.sh
```

Choose **1) all-Docker**. The script builds QUANTIXA, starts it and prints its address.

- **Windows:** run the script in Git Bash.
- **macOS with Docker Desktop:** follow
  [Docker Desktop on Windows and macOS](../INSTALL.md#docker-desktop-on-windows-and-macos).
- **Other ways to install:** see [INSTALL.md](../INSTALL.md).

Build from this repository, as shown above. The ready-made images named `ghcr.io/baarai/artex` come
from the original project and still show its name, ARTEX.

You will also see `artex` in commands, file names and settings such as `ARTEX_BIND_ADDR`. Those
technical names are unchanged on purpose.

## 2. First sign-in

1. On the server, open <http://localhost:8787>.
2. The setup page asks for a one-time token. To see it, run:

   ```bash
   docker compose logs artex | grep "Setup token"
   ```

3. Paste the token and choose a password of at least 12 characters.

After that, sign in with the username **QUANTIXA** (already filled in) and your password. The
**Sign in** button works only after you tick **I have read and agree to Terms of Use**.

If you upgraded from ARTEX, your password stays the same. Only the username changed.

To change your password or language later, use the account menu at the bottom of the side menu and the
layout settings at the top of the page.

## 3. Connect an AI model

The agents cannot work until a model is connected.

1. Open **AI & Tools → LLM** and select **Create**.
2. Enter a name, then choose the **Format** (your provider) and the **Model**.
3. Paste your **API Key**. Fill in **Base URL** only if your provider gave you one.
4. Select **Test connection**, then **Create**.
5. On the new card, select **Set as active**.

The model provider charges you for use, and it receives the information the agents work with. Check
that your agreement with the target's owner allows this.

## 4. Install the Android app

You need Android 8.0 or later.

1. Copy `QUANTIXA-1.0.0.apk` to your phone and tap it.
2. If Android asks, allow your browser or file manager to **install unknown apps**. Play Protect may
   also warn you, because the app does not come from the Play Store.
3. Open **QUANTIXA**.

<img src="../screenshots/android-connect.png" alt="Address screen of the Android app" width="220">

### Look around with the demo

Tap **Try the offline demo**. It shows made-up data, works without a connection and tests nothing.
Changes you make in it are not real.

### Connect to your server

A new server accepts connections only from its own computer. Choose one way to reach it from the
phone:

**HTTPS address (recommended).** Put a reverse proxy with a certificate in front of the server. The
[README](../README.md#reverse-proxy-deployment-https--exposing-only-443) has a ready-made nginx
example. In the app, enter an address such as `https://quantixa.example.com`.

**Private network or VPN.** In the `.env` file on the server, set:

```bash
ARTEX_BIND_ADDR=0.0.0.0
```

Apply it with `docker compose up -d artex`. In the app, enter the server's network address with the
port, such as `http://192.168.1.20:8787`. The app warns you that the connection is not encrypted.
Continue only on a network you trust, and never open this port to the internet.

`localhost` does not work in the app, because on a phone it means the phone itself.

### Use the app

- **Reload** refreshes the page.
- **Server** returns to the address screen, where you can switch servers or open the demo.
- The menu icon at the top left opens the console menu.
- Reports and exports are saved to your **Downloads** folder.
- Links to other websites open in your browser.

If you lose your phone, change your password from another device. That signs out the phone.

## 5. Run your first test

Start with something harmless that you own, such as a test website.

**Add the target's owner and scope (recommended)**

1. Open **Engagements → Assets** and select **Add company**.
2. Enter a name. Under **Asset scope**, list the domains, IP addresses and ranges you may test, one
   per line. Select **Save**.

**Create the task**

1. Open **Engagements → Tasks** and select **New task**.
2. Fill in the form:

   | Field | What to enter |
   | --- | --- |
   | **Name** | A short name you will recognize |
   | **Description** | Background and rules, such as "Staging site. No load testing. Office hours only." |
   | **Goal** | The target and the result you want, such as "Find and document unauthorized access to user records on staging.example.com" |
   | **Linked company asset scope** | The company you added |
   | **Task-level asset intercept / allow rules** | Extra targets to block, or the only ones to allow |
   | **Test accounts** | Logins the agents may use. Never use real customers' accounts. They are sent to your AI provider. |

3. Open **Advanced settings** and check that **Target gate** is on. It is on by default when you link
   a company or add asset rules, and off otherwise.
4. Select **Create**.

**Follow the task.** Select the eye icon next to it. The main tabs are:

| Tab | What it shows |
| --- | --- |
| **Sessions** | What each agent is doing. You can message the main agent here. |
| **Overview** | Goals, progress and task settings |
| **Exploration graph** | How each step led to the next |
| **Findings** | Problems found so far |
| **Asset coverage** | What has and has not been tested |
| **Interception approval** | Actions waiting for your decision |
| **Report** | The written report |

Use **Pause** at the top to stop the work, for example if a target slows down.

![A task's Sessions tab](../screenshots/sessions.png)

## 6. Approve or deny risky actions

The agents stop and ask when an action matches one of your rules or reaches a target that has not been
approved.

1. Open **Guardrails → Approval Records**, or the task's **Interception approval** tab.
2. Expand the request to see the exact command, the target and the reason.
3. Approve it only if the target is in scope and you understand what the command does. Otherwise,
   deny it.

![Approval Records page](../screenshots/intercept.png)

To set your own rules, open **Guardrails → Interception Rules** and select **Create rule**. A rule can
ask first or block outright. Rules with a higher priority number are checked first, and the first
match wins. To forbid particular domains or addresses, use **Guardrails → Asset Interception**.

**Turbo mode** approves most requests without asking you. Leave it off unless you are in an isolated
lab.

## 7. Review findings and reports

AI agents make mistakes. Check every finding yourself before you report it.

1. Open **Engagements → Findings** and expand a finding to read its details and evidence.
2. Set its status, for example to **Confirmed** or **False positive**.
3. Select **Retest** to have the agents check it again, for example after a fix. Select **Deepen** to
   explore it further.
4. Track where the report stands in the **Report** column, such as **Submitted** or **Accepted**.

![Findings page](../screenshots/findings.png)

To share results:

- **One task:** open its **Report** tab and select **Download**. The report is a Markdown file.
- **Several findings:** select **Export** on the **Findings** page.

Reports can contain passwords and personal data. Store and send them securely.

## 8. What each menu item does

| Menu | Item | Use it to |
| --- | --- | --- |
| **Overview** | Dashboard | See activity, findings and model usage at a glance |
| | Chat | Talk to an agent |
| **Engagements** | Tasks | Create and follow tests |
| | Findings | Review results from all tasks |
| | Assets | Manage companies, domains, addresses and services |
| | Asset Sync | Import assets from ScopeSentry |
| | Workspace | Browse files the agents created |
| **Evidence** | Traffic | Inspect recorded web requests and responses |
| | Browser | See the agents' browser |
| | Tool Execution | See the commands that ran |
| | LLM Recording | See what was sent to the AI model |
| **AI & Tools** | LLM | Connect AI models |
| | Agent, Skill, Tools, MCP | Change how agents work and what they can use |
| **Guardrails** | Interception Rules | Decide which actions need approval or are blocked |
| | Asset Interception | Block or allow targets |
| | Approval Records | Decide requests and see past decisions |
| **Administration** | Notifications | Send alerts to other services |
| | Chat bot | Use QUANTIXA from a chat app |
| | Logs | See server messages |
| | System Settings | Traffic recording, request speed, proxies and more |

## 9. Look after the server

Run these commands in the `artex` folder on the server.

| To | Run |
| --- | --- |
| Check that it is running | `docker compose ps` |
| See its messages | `docker compose logs artex` |
| Stop it | `docker compose down` |
| Start it | `docker compose up -d` |
| Update it | `./update.sh` |
| Back it up | `scripts/backup.sh --with-data` |
| Reset a forgotten password | `./reset-password.sh -m docker`, then `docker compose restart artex` |

Do not add `-v` to `docker compose down`. It deletes your data.

**Back up the `keys` folder as well**, and keep it apart from the other backups. Without it, saved API
keys and other secrets cannot be recovered. With Docker Desktop, `keys` and `data` are Docker volumes:
see [Backups](../README.md#backups).

## 10. Fix common problems

| Problem | What to do |
| --- | --- |
| **Sign in** is greyed out | Tick **I have read and agree to Terms of Use**. |
| Sign-in is refused after several tries | Wait 15 minutes. The server limits repeated attempts. |
| The app says it could not reach the server | Open the same address in the phone's browser. If that fails too, check the address, the Wi-Fi or VPN, `ARTEX_BIND_ADDR` and the server's firewall. |
| The app says the certificate is not trusted | Use a valid certificate, or install your company's CA certificate on the phone. |
| The app shows a blank page | Update **Android System WebView** and **Chrome** in the Play Store, then tap **Reload**. |
| The app says Android stopped the page | Close other apps, then connect again. |
| Android will not install an app update | It must be signed with the same key as the installed app. Otherwise, uninstall the old one first. |
| The server restarts again and again with `self-test failed` | On Docker Desktop, follow [these steps](../INSTALL.md#docker-desktop-on-windows-and-macos). |
| The first task fails with `No such image` | Run `docker compose --profile build-only build artex-worker artex-egress-proxy`. |
| A task does nothing | Check that a model is active under **LLM** and passes **Test connection**, and look for requests waiting for approval. |

## License

QUANTIXA is a modified version of ARTEX and uses the same license, AGPL-3.0. If you let other people
use your server over a network, you must offer them its source code, including your changes. The sign-in
page links to it. See [NOTICE.md](../NOTICE.md).
